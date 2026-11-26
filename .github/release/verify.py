#!/usr/bin/env python3
"""Read-only release verification gate.

The release workflow calls this script before retaining a build bundle, before
uploading draft assets, after uploading, and after publishing. It never writes
to GitHub, never obtains secrets, and fails closed on ambiguous input.
"""

from __future__ import annotations

import argparse
import contextlib
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

EXPECTED_PRIMARY_FINGERPRINT = "1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB"
EXPECTED_SIGNING_SUBKEY_FINGERPRINT = "F9CD055DC254F2154F47AF4FA23DAFF82D91392D"
EXPECTED_PUBLIC_KEY_SHA256 = "030ce2568ab391b652e61ccc98f1acf6851d3c6df14e59ba219afc58b2bdf48b"

TAG_PATTERN = re.compile(r"^v(?P<version>[0-9]+\.[0-9]+\.[0-9]+)$")
SHA_PATTERN = re.compile(r"^[0-9a-f]{40,64}$")
REPO_PATTERN = re.compile(r"^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")
MANIFEST_LINE_PATTERN = re.compile(r"^([0-9a-f]{64})  ([A-Za-z0-9._-]+)$")
ASSET_DIGEST_PATTERN = re.compile(r"^sha256:([0-9a-f]{64})$")

ARCHIVE_TARGETS = (
    "darwin_amd64",
    "darwin_arm64",
    "linux_amd64",
    "linux_arm64",
)
MANIFEST_NAME = "SHA256SUMS"
SIGNATURE_NAME = "SHA256SUMS.sig"


class VerificationError(Exception):
    pass


def fail(message: str) -> None:
    raise VerificationError(message)


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as source:
        for chunk in iter(lambda: source.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def require_regular_file(path: Path, label: str) -> None:
    if path.is_symlink() or not path.is_file():
        fail(f"{label} is missing, not a regular file, or a symlink: {path}")


def expected_archive_names(tag: str) -> list[str]:
    match = TAG_PATTERN.fullmatch(tag)
    if not match:
        fail(f"release tag is not a strict vX.Y.Z tag: {tag!r}")
    version = match.group("version")
    return [f"valado_{version}_{target}.tar.gz" for target in ARCHIVE_TARGETS]


def validate_tag_sha(tag: str, sha: str) -> None:
    expected_archive_names(tag)
    if sha != sha.lower() or not SHA_PATTERN.fullmatch(sha):
        fail(f"release SHA is not a full lowercase Git object ID: {sha!r}")


def validate_repo(repo: str) -> str:
    if not REPO_PATTERN.fullmatch(repo):
        fail(f"repository must be owner/name, got {repo!r}")
    return repo


def validate_public_key(path: Path) -> None:
    require_regular_file(path, "public key")
    actual = sha256_file(path)
    if actual != EXPECTED_PUBLIC_KEY_SHA256:
        fail(f"public key digest {actual} does not match the repository trust anchor")


def run_command(args: list[str], *, label: str, check: bool = True) -> subprocess.CompletedProcess[str]:
    environment = dict(os.environ)
    environment["GH_PROMPT_DISABLED"] = "1"
    environment["NO_COLOR"] = "1"
    process = subprocess.run(
        args,
        check=False,
        capture_output=True,
        text=True,
        env=environment,
    )
    if check and process.returncode != 0:
        detail = process.stderr.strip() or process.stdout.strip() or "no output"
        fail(f"{label} failed with status {process.returncode}: {detail[-2000:]}")
    return process


@contextlib.contextmanager
def public_keyring(public_key: Path):
    validate_public_key(public_key)
    home = Path(tempfile.mkdtemp(prefix="valado-gpg-", dir="/tmp"))
    try:
        run_command(
            ["gpg", "--homedir", str(home), "--batch", "--no-tty", "--import", str(public_key)],
            label="import public key",
        )
        yield home
    finally:
        shutil.rmtree(home, ignore_errors=True)


def gpg_records(output: str) -> list[dict[str, object]]:
    records: list[dict[str, object]] = []
    current: dict[str, object] | None = None
    for line in output.splitlines():
        fields = line.split(":")
        if not fields:
            continue
        kind = fields[0]
        if kind in {"pub", "sec", "sub", "ssb"}:
            current = {"kind": kind, "fields": fields, "fingerprint": None, "signatures": []}
            records.append(current)
        elif kind == "fpr" and current is not None and len(fields) > 9:
            current["fingerprint"] = fields[9].upper()
        elif kind == "sig" and current is not None:
            signatures = current["signatures"]
            if not isinstance(signatures, list):
                fail("internal GPG signature record is malformed")
            signatures.append(fields)
    return records


def verify_public_key_binding(home: Path) -> None:
    output = run_command(
        [
            "gpg",
            "--homedir",
            str(home),
            "--batch",
            "--with-colons",
            "--check-sigs",
            EXPECTED_PRIMARY_FINGERPRINT,
        ],
        label="check public key signatures",
    ).stdout
    records = gpg_records(output)
    primaries = [
        record
        for record in records
        if record["kind"] == "pub" and record["fingerprint"] == EXPECTED_PRIMARY_FINGERPRINT
    ]
    subkeys = [
        record
        for record in records
        if record["kind"] == "sub" and record["fingerprint"] == EXPECTED_SIGNING_SUBKEY_FINGERPRINT
    ]
    if len(primaries) != 1:
        fail("repository public key does not contain exactly one expected primary key")
    if len(subkeys) != 1:
        fail("repository public key does not contain exactly one expected signing subkey")

    primary = primaries[0]
    subkey = subkeys[0]
    primary_fields = primary["fields"]
    subkey_fields = subkey["fields"]
    if not isinstance(primary_fields, list) or not isinstance(subkey_fields, list):
        fail("GPG key records are malformed")
    if len(primary_fields) <= 11 or len(subkey_fields) <= 11:
        fail("GPG key records are missing capability fields")
    if "s" not in subkey_fields[11]:
        fail("expected signing subkey does not advertise the signing capability")

    def has_valid_primary_signature(record: dict[str, object]) -> bool:
        signatures = record["signatures"]
        if not isinstance(signatures, list):
            fail("GPG signature records are malformed")
        for signature in signatures:
            if not isinstance(signature, list) or len(signature) < 2:
                continue
            if signature[1] != "!":
                continue
            if any(str(field).upper() == EXPECTED_PRIMARY_FINGERPRINT for field in signature):
                return True
        return False

    if not has_valid_primary_signature(primary):
        fail("primary key self-signature is not valid")
    if not has_valid_primary_signature(subkey):
        fail("signing subkey binding signature is not valid")


def parse_gpg_status(output: str) -> None:
    valid_signatures: list[list[str]] = []
    forbidden = {
        "BADSIG",
        "ERRSIG",
        "EXPSIG",
        "EXPKEYSIG",
        "REVKEYSIG",
        "NO_PUBKEY",
        "FAILURE",
    }
    for line in output.splitlines():
        if not line.startswith("[GNUPG:] "):
            continue
        parts = line[len("[GNUPG:] ") :].split()
        if not parts:
            continue
        if parts[0] in forbidden:
            fail(f"GPG reported {parts[0]}")
        if parts[0] == "VALIDSIG":
            valid_signatures.append(parts)
    if len(valid_signatures) != 1:
        fail("expected exactly one GPG VALIDSIG status")
    fields = valid_signatures[0]
    if len(fields) < 11:
        fail("GPG VALIDSIG status does not include the primary-key fingerprint")
    if fields[1].upper() != EXPECTED_SIGNING_SUBKEY_FINGERPRINT:
        fail("signature was not made by the expected signing subkey")
    if fields[-1].upper() != EXPECTED_PRIMARY_FINGERPRINT:
        fail("signature is not bound to the expected primary key")


def verify_manifest_signature(home: Path, bundle: Path) -> None:
    manifest = bundle / MANIFEST_NAME
    signature = bundle / SIGNATURE_NAME
    require_regular_file(manifest, "checksum manifest")
    require_regular_file(signature, "checksum signature")
    process = run_command(
        [
            "gpg",
            "--homedir",
            str(home),
            "--batch",
            "--no-tty",
            "--no-auto-key-retrieve",
            "--status-fd",
            "1",
            "--verify",
            str(signature),
            str(manifest),
        ],
        label="verify checksum signature",
        check=False,
    )
    parse_gpg_status(process.stdout)
    if process.returncode != 0:
        fail("GPG rejected the checksum signature")


def verify_bundle(bundle: Path, tag: str, public_key: Path) -> dict[str, str]:
    expected_archives = expected_archive_names(tag)
    expected_names = set(expected_archives) | {MANIFEST_NAME, SIGNATURE_NAME}
    if bundle.is_symlink() or not bundle.is_dir():
        fail(f"bundle is missing or not a directory: {bundle}")
    with os.scandir(bundle) as iterator:
        entries = list(iterator)
    names = {entry.name for entry in entries}
    if len(entries) != 6 or names != expected_names:
        missing = sorted(expected_names - names)
        extra = sorted(names - expected_names)
        fail(f"bundle does not contain exactly the six expected files; missing={missing} extra={extra}")
    for entry in entries:
        if not entry.is_file(follow_symlinks=False):
            fail(f"bundle entry is not a regular file: {entry.name}")

    with public_keyring(public_key) as home:
        verify_public_key_binding(home)
        verify_manifest_signature(home, bundle)

    manifest = (bundle / MANIFEST_NAME).read_text(encoding="utf-8")
    if "\x00" in manifest:
        fail("checksum manifest contains a NUL byte")
    lines = manifest.splitlines()
    if len(lines) != len(expected_archives):
        fail("checksum manifest must contain exactly four entries")
    manifest_digests: dict[str, str] = {}
    for line in lines:
        match = MANIFEST_LINE_PATTERN.fullmatch(line)
        if not match:
            fail(f"checksum manifest contains an unexpected line: {line!r}")
        digest, name = match.groups()
        if name not in expected_archives:
            fail(f"checksum manifest contains an unexpected archive: {name!r}")
        if name in manifest_digests:
            fail(f"checksum manifest contains a duplicate archive: {name!r}")
        manifest_digests[name] = digest
    if set(manifest_digests) != set(expected_archives):
        fail("checksum manifest does not cover exactly the four expected archives")

    digests: dict[str, str] = {}
    for name in expected_archives:
        actual = sha256_file(bundle / name)
        if actual != manifest_digests[name]:
            fail(f"archive digest does not match the checksum manifest: {name}")
        digests[name] = actual
    digests[MANIFEST_NAME] = sha256_file(bundle / MANIFEST_NAME)
    digests[SIGNATURE_NAME] = sha256_file(bundle / SIGNATURE_NAME)
    return digests


def verify_signing_key(public_key: Path) -> None:
    primary = os.environ.get("VALADO_GPG_PRIMARY_FINGERPRINT", "")
    subkey = os.environ.get("VALADO_GPG_SIGNING_FINGERPRINT", "")
    if primary.upper() != EXPECTED_PRIMARY_FINGERPRINT:
        fail("VALADO_GPG_PRIMARY_FINGERPRINT does not match the release trust anchor")
    if subkey.upper() != EXPECTED_SIGNING_SUBKEY_FINGERPRINT:
        fail("VALADO_GPG_SIGNING_FINGERPRINT does not match the release trust anchor")
    if not os.environ.get("GNUPGHOME"):
        fail("GNUPGHOME must name the isolated signing key home")

    output = run_command(
        [
            "gpg",
            "--batch",
            "--with-colons",
            "--list-secret-keys",
            EXPECTED_SIGNING_SUBKEY_FINGERPRINT,
        ],
        label="list signing secret key",
    ).stdout
    records = gpg_records(output)
    primary_secrets = [
        record
        for record in records
        if record["kind"] == "sec" and record["fingerprint"] == EXPECTED_PRIMARY_FINGERPRINT
    ]
    subkey_secrets = [
        record
        for record in records
        if record["kind"] == "ssb" and record["fingerprint"] == EXPECTED_SIGNING_SUBKEY_FINGERPRINT
    ]
    if len(primary_secrets) != 1:
        fail("isolated GPG home does not contain the expected primary secret key")
    if len(subkey_secrets) != 1:
        fail("isolated GPG home does not contain the expected signing secret subkey")
    fields = subkey_secrets[0]["fields"]
    if not isinstance(fields, list) or len(fields) <= 11:
        fail("GPG secret key record is malformed")
    if "s" not in fields[11]:
        fail("expected signing secret subkey does not advertise the signing capability")

    with public_keyring(public_key) as home:
        verify_public_key_binding(home)


def gh_json(arguments: list[str]) -> object:
    process = run_command(
        ["gh", "api", "-H", "X-GitHub-Api-Version: 2022-11-28", *arguments],
        label="GitHub API read",
    )
    if not process.stdout.strip():
        fail("GitHub API read returned no JSON")
    try:
        return json.loads(process.stdout)
    except json.JSONDecodeError as error:
        fail(f"GitHub API returned invalid JSON: {error}")


def flatten_pages(value: object) -> list[object]:
    if not isinstance(value, list):
        fail("paginated GitHub response is not a JSON array")
    if not value:
        return []
    if all(isinstance(item, list) for item in value):
        return [item for page in value for item in page]
    if all(isinstance(item, dict) for item in value):
        return list(value)
    fail("paginated GitHub response has an unexpected shape")


def list_releases(repo: str) -> list[object]:
    return flatten_pages(gh_json(["--paginate", "--slurp", f"repos/{repo}/releases?per_page=100"]))


def get_release(repo: str, release_id: int) -> dict[str, object]:
    value = gh_json([f"repos/{repo}/releases/{release_id}"])
    if not isinstance(value, dict):
        fail("GitHub release lookup did not return an object")
    return value


def list_assets(repo: str, release_id: int) -> list[object]:
    return flatten_pages(
        gh_json(["--paginate", "--slurp", f"repos/{repo}/releases/{release_id}/assets?per_page=100"])
    )


def get_git_object(repo: str, path: str, kind: str) -> dict[str, object]:
    value = gh_json([f"repos/{repo}/{path}"])
    if not isinstance(value, dict):
        fail(f"GitHub {kind} lookup did not return an object")
    return value


def verify_tag_commit(repo: str, tag: str, expected_sha: str) -> None:
    value = get_git_object(repo, f"git/ref/tags/{tag}", "tag ref")
    target = value.get("object")
    if not isinstance(target, dict):
        fail("tag ref does not contain an object")
    for _ in range(10):
        object_type = target.get("type")
        object_sha = target.get("sha")
        if not isinstance(object_sha, str) or not SHA_PATTERN.fullmatch(object_sha.lower()):
            fail("tag resolution returned an invalid Git object ID")
        if object_type == "commit":
            if object_sha.lower() != expected_sha.lower():
                fail("release tag does not resolve to the released commit")
            return
        if object_type != "tag":
            fail(f"release tag resolves to an unsupported Git object type: {object_type!r}")
        value = get_git_object(repo, f"git/tags/{object_sha}", "tag object")
        target = value.get("object")
        if not isinstance(target, dict):
            fail("annotated tag does not contain an object")
    fail("release tag object nesting is too deep")


def release_identity(release: dict[str, object], tag: str, expected_sha: str) -> tuple[int, bool]:
    release_id = release.get("id")
    if not isinstance(release_id, int) or release_id <= 0:
        fail("release does not have a positive numeric ID")
    if release.get("tag_name") != tag:
        fail("release tag does not match the expected tag")
    draft = release.get("draft")
    if not isinstance(draft, bool):
        fail("release does not expose a boolean draft state")
    target = release.get("target_commitish")
    if not isinstance(target, str) or target.lower() != expected_sha.lower():
        fail("release target commit does not match the expected SHA")
    return release_id, draft


def matching_releases(releases: list[object], tag: str, expected_sha: str) -> list[dict[str, object]]:
    matches: list[dict[str, object]] = []
    for release in releases:
        if not isinstance(release, dict):
            fail("GitHub release list contains a non-object entry")
        if release.get("tag_name") != tag:
            continue
        release_identity(release, tag, expected_sha)
        matches.append(release)
    return matches


def verify_release_state(
    repo: str,
    tag: str,
    sha: str,
    expected_release_id: int | None,
    *,
    phase: str,
    digests: dict[str, str] | None,
) -> int:
    releases = list_releases(repo)
    matches = matching_releases(releases, tag, sha)
    drafts = [release for release in matches if release.get("draft") is True]
    published = [release for release in matches if release.get("draft") is False]

    if phase == "draft":
        if len(drafts) != 1:
            fail("expected exactly one draft release for the tag")
        if published:
            fail("a published release already exists for the tag")
    elif phase == "uploaded":
        if len(drafts) != 1:
            fail("expected exactly one draft release for the tag")
        if published:
            fail("a published release already exists for the tag")
    elif phase == "published":
        if drafts:
            fail("a draft release still exists for the tag")
        if len(published) != 1:
            fail("expected exactly one published release for the tag")
    else:
        fail(f"unsupported release phase: {phase}")

    selected = drafts[0] if phase in {"draft", "uploaded"} else published[0]
    selected_id, selected_draft = release_identity(selected, tag, sha)
    if expected_release_id is not None and selected_id != expected_release_id:
        fail("release ID does not match the expected retained release ID")
    if phase == "published" and selected_draft:
        fail("expected a published release")
    if phase in {"draft", "uploaded"} and not selected_draft:
        fail("expected a draft release")

    refreshed = get_release(repo, selected_id)
    refreshed_id, refreshed_draft = release_identity(refreshed, tag, sha)
    if refreshed_id != selected_id:
        fail("release identity changed during verification")
    if phase == "published":
        if refreshed_draft:
            fail("release identity changed to draft during verification")
    elif not refreshed_draft:
        fail("release identity changed to published during verification")

    assets = list_assets(repo, selected_id)
    if phase == "draft":
        if assets:
            fail("draft release must have no assets before upload")
    else:
        if digests is None:
            fail("uploaded and published verification require the local bundle digests")
        verify_assets(assets, digests)
    verify_tag_commit(repo, tag, sha)
    return selected_id


def verify_assets(assets: list[object], digests: dict[str, str]) -> None:
    expected_names = set(digests)
    seen: dict[str, str] = {}
    for asset in assets:
        if not isinstance(asset, dict):
            fail("release asset list contains a non-object entry")
        name = asset.get("name")
        state = asset.get("state")
        digest = asset.get("digest")
        if not isinstance(name, str) or name not in expected_names:
            fail(f"release contains an unexpected asset: {name!r}")
        if name in seen:
            fail(f"release contains a duplicate asset: {name!r}")
        if state != "uploaded":
            fail(f"release asset is not uploaded: {name!r} state={state!r}")
        if not isinstance(digest, str):
            fail(f"release asset has no digest: {name!r}")
        match = ASSET_DIGEST_PATTERN.fullmatch(digest)
        if not match:
            fail(f"release asset does not have a SHA-256 digest: {name!r}")
        expected = f"sha256:{digests[name]}"
        if digest.lower() != expected:
            fail(f"release asset digest does not match the retained bundle: {name!r}")
        seen[name] = digest
    if set(seen) != expected_names:
        missing = sorted(expected_names - set(seen))
        fail(f"release is missing expected assets: {missing}")


def positive_release_id(value: str) -> int:
    try:
        parsed = int(value)
    except ValueError as error:
        raise argparse.ArgumentTypeError("release ID must be a positive integer") from error
    if parsed <= 0:
        raise argparse.ArgumentTypeError("release ID must be a positive integer")
    return parsed


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    subparsers = parser.add_subparsers(dest="command", required=True)

    signing = subparsers.add_parser("signing-key", help="verify the isolated signing key")
    signing.add_argument("--public-key", type=Path, default=Path("release/public.asc"))

    bundle = subparsers.add_parser("bundle", help="verify the retained local bundle")
    bundle.add_argument("--bundle", type=Path, required=True)
    bundle.add_argument("--tag", required=True)
    bundle.add_argument("--sha", required=True)
    bundle.add_argument("--public-key", type=Path, default=Path("release/public.asc"))

    draft = subparsers.add_parser("draft", help="verify the empty draft release and print its ID")
    draft.add_argument("--tag", required=True)
    draft.add_argument("--sha", required=True)
    draft.add_argument("--release-id", type=positive_release_id)
    draft.add_argument("--repo", default=os.environ.get("GITHUB_REPOSITORY", ""))

    uploaded = subparsers.add_parser("uploaded", help="verify uploaded draft assets")
    uploaded.add_argument("--bundle", type=Path, required=True)
    uploaded.add_argument("--tag", required=True)
    uploaded.add_argument("--sha", required=True)
    uploaded.add_argument("--release-id", type=positive_release_id, required=True)
    uploaded.add_argument("--repo", default=os.environ.get("GITHUB_REPOSITORY", ""))
    uploaded.add_argument("--public-key", type=Path, default=Path("release/public.asc"))

    published = subparsers.add_parser("published", help="verify the published release")
    published.add_argument("--bundle", type=Path, required=True)
    published.add_argument("--tag", required=True)
    published.add_argument("--sha", required=True)
    published.add_argument("--release-id", type=positive_release_id, required=True)
    published.add_argument("--repo", default=os.environ.get("GITHUB_REPOSITORY", ""))
    published.add_argument("--public-key", type=Path, default=Path("release/public.asc"))

    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    try:
        if args.command == "signing-key":
            verify_signing_key(args.public_key)
            return 0
        validate_tag_sha(args.tag, args.sha)
        if args.command == "bundle":
            verify_bundle(args.bundle, args.tag, args.public_key)
            return 0
        repo = validate_repo(args.repo)
        if args.command == "draft":
            release_id = verify_release_state(
                repo,
                args.tag,
                args.sha,
                args.release_id,
                phase="draft",
                digests=None,
            )
            print(release_id)
            return 0
        digests = verify_bundle(args.bundle, args.tag, args.public_key)
        phase = "uploaded" if args.command == "uploaded" else "published"
        verify_release_state(
            repo,
            args.tag,
            args.sha,
            args.release_id,
            phase=phase,
            digests=digests,
        )
        return 0
    except VerificationError as error:
        print(f"verify.py: {error}", file=sys.stderr)
        return 1
    except OSError as error:
        print(f"verify.py: required command or file failed: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())

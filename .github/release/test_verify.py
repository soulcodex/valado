#!/usr/bin/env python3
"""Behavior tests for the release verification gate."""

from __future__ import annotations

import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
import textwrap
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
VERIFY = Path(__file__).with_name("verify.py")
PUBLIC_KEY = ROOT / "release/public.asc"
REAL_GPG = shutil.which("gpg")
SHA = "a" * 40
OTHER_SHA = "b" * 40
REPO = "soulcodex/valado"
TAG = "v0.1.0"
RELEASE_ID = 123
TARGETS = ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64")
VALID_STATUS = """\
[GNUPG:] NEWSIG
[GNUPG:] KEY_CONSIDERED 1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB 0
[GNUPG:] GOODSIG A23DAFF82D91392D Valado Release Signing <info@soulcodex.es>
[GNUPG:] VALIDSIG F9CD055DC254F2154F47AF4FA23DAFF82D91392D 2026-11-26 1795734000 0 4 0 22 8 00 1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB
[GNUPG:] TRUST_UNDEFINED 0 pgp
"""
SECRET_LISTING = """\
sec:-:255:22:0CDE73F1F87D01DB:1795613067:1858685067::-:::cSC:::::ed25519:::0:
fpr:::::::::1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB:
uid:-::::1795613067::8FA0C421E89C2BC126EA9472581746376D5277F9::Valado Release Signing <info@soulcodex.es>::::::::::0:
ssb:-:255:22:A23DAFF82D91392D:1795613233:1858685233:::::s:::::ed25519::
fpr:::::::::F9CD055DC254F2154F47AF4FA23DAFF82D91392D:
"""
SECRET_LISTING_WITHOUT_SUBKEY = """\
sec:-:255:22:0CDE73F1F87D01DB:1795613067:1858685067::-:::cSC:::::ed25519:::0:
fpr:::::::::1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB:
"""

FAKE_GPG = """\
#!/usr/bin/env python3
import os
import sys

args = sys.argv[1:]
if "--verify" in args:
    status = os.environ.get("FAKE_GPG_STATUS")
    if status is None:
        sys.exit(2)
    with open(status, encoding="utf-8") as fixture:
        sys.stdout.write(fixture.read())
    sys.exit(int(os.environ.get("FAKE_GPG_EXIT", "0")))
if "--list-secret-keys" in args and os.environ.get("FAKE_GPG_SECRET"):
    with open(os.environ["FAKE_GPG_SECRET"], encoding="utf-8") as fixture:
        sys.stdout.write(fixture.read())
    sys.exit(0)
real = os.environ["REAL_GPG"]
os.execv(real, [real, *args])
"""

FAKE_GH = """\
#!/usr/bin/env python3
import json
import os
import sys

args = sys.argv[1:]
if not args or args[0] != "api":
    sys.exit(2)
path = args[-1]
log = os.environ.get("FAKE_GH_LOG")
if log:
    with open(log, "a", encoding="utf-8") as output:
        output.write(" ".join(args) + "\\n")
with open(os.environ["FAKE_GH_RESPONSES"], encoding="utf-8") as source:
    responses = json.load(source)
if path not in responses:
    sys.exit(1)
print(json.dumps(responses[path]))
"""


def file_digest(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def write_executable(path: Path, content: str) -> None:
    path.write_text(content, encoding="utf-8")
    path.chmod(0o755)


def release(release_id: int, tag: str, draft: bool, sha: str) -> dict[str, object]:
    return {"id": release_id, "tag_name": tag, "draft": draft, "target_commitish": sha}


def asset(name: str, digest: str, *, state: str = "uploaded", digest_value: str | None = None) -> dict[str, object]:
    return {
        "name": name,
        "state": state,
        "digest": f"sha256:{digest}" if digest_value is None else digest_value,
    }


class ReleaseVerificationTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        if not REAL_GPG:
            raise unittest.SkipTest("gpg is required for release verification tests")

    def setUp(self) -> None:
        self.temporary = tempfile.TemporaryDirectory()
        self.root = Path(self.temporary.name)
        self.bin_dir = self.root / "bin"
        self.bin_dir.mkdir()
        write_executable(self.bin_dir / "gpg", FAKE_GPG)
        write_executable(self.bin_dir / "gh", FAKE_GH)
        self.status = self.root / "status.txt"
        self.status.write_text(VALID_STATUS, encoding="utf-8")
        self.secret = self.root / "secret.txt"
        self.secret.write_text(SECRET_LISTING, encoding="utf-8")
        self.gh_log = self.root / "gh.log"
        self.responses = self.root / "responses.json"
        self.responses.write_text("{}", encoding="utf-8")
        self.gnupg_home = self.root / "gnupg"
        self.gnupg_home.mkdir(mode=0o700)

    def tearDown(self) -> None:
        self.temporary.cleanup()

    def environment(self, **overrides: str) -> dict[str, str]:
        environment = dict(os.environ)
        environment["PATH"] = f"{self.bin_dir}{os.pathsep}{environment['PATH']}"
        environment["REAL_GPG"] = REAL_GPG or ""
        environment["FAKE_GPG_STATUS"] = str(self.status)
        environment["FAKE_GPG_SECRET"] = str(self.secret)
        environment["FAKE_GH_RESPONSES"] = str(self.responses)
        environment["FAKE_GH_LOG"] = str(self.gh_log)
        environment["GITHUB_REPOSITORY"] = REPO
        environment["GNUPGHOME"] = str(self.gnupg_home)
        environment.update(overrides)
        return environment

    def run_verify(self, *arguments: str, **overrides: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            [sys.executable, str(VERIFY), *arguments],
            cwd=ROOT,
            env=self.environment(**overrides),
            check=False,
            capture_output=True,
            text=True,
        )

    def set_responses(self, responses: dict[str, object]) -> None:
        self.responses.write_text(json.dumps(responses), encoding="utf-8")

    def make_bundle(self, *, version: str = "0.1.0") -> Path:
        bundle = self.root / "bundle"
        bundle.mkdir()
        names = [f"valado_{version}_{target}.tar.gz" for target in TARGETS]
        for name in names:
            (bundle / name).write_bytes(f"archive:{name}".encode())
        lines = [f"{file_digest(bundle / name)}  {name}" for name in names]
        (bundle / "SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="utf-8")
        (bundle / "SHA256SUMS.sig").write_bytes(b"public-fixture-placeholder")
        return bundle

    def bundle_digests(self, bundle: Path) -> dict[str, str]:
        return {
            path.name: file_digest(path)
            for path in sorted(bundle.iterdir())
            if path.is_file()
        }

    def standard_responses(self, bundle: Path, **changes: object) -> dict[str, object]:
        digests = self.bundle_digests(bundle)
        names = sorted(digests)
        assets = [asset(name, digests[name]) for name in names]
        responses: dict[str, object] = {
            f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
            f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
            f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [assets],
            f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
        }
        responses.update(changes)
        return responses

    def assert_no_write_calls(self) -> None:
        if not self.gh_log.exists():
            return
        for line in self.gh_log.read_text(encoding="utf-8").splitlines():
            for marker in ("--method", " -X ", "POST", "PATCH", "DELETE"):
                self.assertNotIn(marker, line)


class BundleTests(ReleaseVerificationTest):
    def test_valid_bundle(self) -> None:
        bundle = self.make_bundle()
        result = self.run_verify(
            "bundle",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--public-key",
            str(PUBLIC_KEY),
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "")

    def test_missing_archive(self) -> None:
        bundle = self.make_bundle()
        (bundle / f"valado_0.1.0_{TARGETS[0]}.tar.gz").unlink()
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("six expected files", result.stderr)

    def test_extra_file(self) -> None:
        bundle = self.make_bundle()
        (bundle / "extra.txt").write_text("extra", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("six expected files", result.stderr)

    def test_tampered_archive(self) -> None:
        bundle = self.make_bundle()
        (bundle / f"valado_0.1.0_{TARGETS[0]}.tar.gz").write_bytes(b"tampered")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("does not match the checksum manifest", result.stderr)

    def test_missing_manifest_entry(self) -> None:
        bundle = self.make_bundle()
        manifest = bundle / "SHA256SUMS"
        lines = manifest.read_text(encoding="utf-8").splitlines()
        manifest.write_text("\n".join(lines[:-1]) + "\n", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly four entries", result.stderr)

    def test_extra_manifest_entry(self) -> None:
        bundle = self.make_bundle()
        manifest = bundle / "SHA256SUMS"
        with manifest.open("a", encoding="utf-8") as output:
            output.write(f"{'0' * 64}  extra.tar.gz\n")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly four entries", result.stderr)

    def test_duplicate_manifest_entry(self) -> None:
        bundle = self.make_bundle()
        manifest = bundle / "SHA256SUMS"
        lines = manifest.read_text(encoding="utf-8").splitlines()
        lines[1] = lines[0]
        manifest.write_text("\n".join(lines) + "\n", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate archive", result.stderr)

    def test_manifest_path_traversal(self) -> None:
        bundle = self.make_bundle()
        manifest = bundle / "SHA256SUMS"
        lines = manifest.read_text(encoding="utf-8").splitlines()
        lines[0] = f"{'0' * 64}  ../valado_0.1.0_darwin_amd64.tar.gz"
        manifest.write_text("\n".join(lines) + "\n", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unexpected line", result.stderr)

    def test_wrong_tag_names(self) -> None:
        bundle = self.make_bundle(version="0.2.0")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing", result.stderr)

    def test_rejects_non_strict_tag(self) -> None:
        bundle = self.make_bundle()
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", "v0.1", "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("strict vX.Y.Z", result.stderr)

    def test_bad_signature(self) -> None:
        bundle = self.make_bundle()
        self.status.write_text("[GNUPG:] BADSIG A23DAFF82D91392D Valado\n", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("BADSIG", result.stderr)

    def test_wrong_signing_subkey(self) -> None:
        bundle = self.make_bundle()
        self.status.write_text(
            VALID_STATUS.replace("F9CD055DC254F2154F47AF4FA23DAFF82D91392D", "0" * 40).replace(
                "A23DAFF82D91392D", "0" * 16
            ),
            encoding="utf-8",
        )
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("expected signing subkey", result.stderr)

    def test_wrong_primary(self) -> None:
        bundle = self.make_bundle()
        self.status.write_text(
            VALID_STATUS.replace(
                "1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB",
                "0" * 40,
            ),
            encoding="utf-8",
        )
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("expected primary key", result.stderr)

    def test_gpg_failure_exit(self) -> None:
        bundle = self.make_bundle()
        result = self.run_verify(
            "bundle",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            FAKE_GPG_EXIT="1",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("GPG rejected", result.stderr)


class SigningKeyTests(ReleaseVerificationTest):
    def test_valid_signing_key(self) -> None:
        result = self.run_verify(
            "signing-key",
            "--public-key",
            str(PUBLIC_KEY),
            VALADO_GPG_PRIMARY_FINGERPRINT="1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB",
            VALADO_GPG_SIGNING_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D",
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_wrong_primary_variable(self) -> None:
        result = self.run_verify(
            "signing-key",
            VALADO_GPG_PRIMARY_FINGERPRINT="0" * 40,
            VALADO_GPG_SIGNING_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("VALADO_GPG_PRIMARY_FINGERPRINT", result.stderr)

    def test_missing_subkey_secret(self) -> None:
        self.secret.write_text(SECRET_LISTING_WITHOUT_SUBKEY, encoding="utf-8")
        result = self.run_verify(
            "signing-key",
            VALADO_GPG_PRIMARY_FINGERPRINT="1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB",
            VALADO_GPG_SIGNING_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("signing secret subkey", result.stderr)

    def test_requires_isolated_home(self) -> None:
        result = self.run_verify(
            "signing-key",
            VALADO_GPG_PRIMARY_FINGERPRINT="1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB",
            VALADO_GPG_SIGNING_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D",
            GNUPGHOME="",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("GNUPGHOME", result.stderr)


class DraftTests(ReleaseVerificationTest):
    def test_empty_draft_is_resolved(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, f"{RELEASE_ID}\n")

    def test_annotated_tag_resolves_to_commit(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "tag", "sha": OTHER_SHA}},
                f"repos/{REPO}/git/tags/{OTHER_SHA}": {"object": {"type": "commit", "sha": SHA}},
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_missing_draft(self) -> None:
        self.set_responses({f"repos/{REPO}/releases?per_page=100": [[]]})
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly one draft", result.stderr)

    def test_multiple_drafts(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [
                    [release(RELEASE_ID, TAG, True, SHA), release(RELEASE_ID + 1, TAG, True, SHA)]
                ]
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly one draft", result.stderr)

    def test_published_release_blocks_draft(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [
                    [release(RELEASE_ID, TAG, True, SHA), release(RELEASE_ID + 1, TAG, False, SHA)]
                ]
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("published release already exists", result.stderr)

    def test_partial_assets_block_draft(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [
                    [asset("partial.tar.gz", "0" * 64)]
                ],
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("no assets", result.stderr)

    def test_wrong_release_id(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA, "--release-id", "999")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("release ID", result.stderr)

    def test_wrong_tag_commit(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": OTHER_SHA}},
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("does not resolve", result.stderr)

    def test_wrong_release_target_sha(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [
                    [release(RELEASE_ID, TAG, True, OTHER_SHA)]
                ],
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("target commit", result.stderr)

    def test_paginated_release_list(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [
                    [release(RELEASE_ID + 1, "v0.0.1", False, OTHER_SHA)],
                    [release(RELEASE_ID, TAG, True, SHA)],
                ],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_no_mutating_calls_on_refusal(self) -> None:
        self.set_responses({f"repos/{REPO}/releases?per_page=100": [[]]})
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assert_no_write_calls()


class UploadedAndPublishedTests(ReleaseVerificationTest):
    def test_uploaded_bundle_matches_remote(self) -> None:
        bundle = self.make_bundle()
        self.set_responses(self.standard_responses(bundle))
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_uploaded_assets_paginate(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        assert isinstance(assets, list)
        flat = assets[0]
        assert isinstance(flat, list)
        responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"] = [
            flat[:2],
            flat[2:4],
            flat[4:],
        ]
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_uploaded_missing_asset(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        assert isinstance(assets, list)
        flat = assets[0]
        assert isinstance(flat, list)
        assets[0] = flat[:-1]
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing expected assets", result.stderr)

    def test_uploaded_extra_asset(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        assert isinstance(assets, list)
        flat = assets[0]
        assert isinstance(flat, list)
        flat.append(asset("extra.tar.gz", "0" * 64))
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unexpected asset", result.stderr)

    def test_uploaded_duplicate_asset(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        assert isinstance(assets, list)
        flat = assets[0]
        assert isinstance(flat, list)
        flat.append(flat[0])
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate asset", result.stderr)

    def test_uploaded_starter_asset(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        assert isinstance(assets, list)
        flat = assets[0]
        assert isinstance(flat, list)
        flat[0]["state"] = "starter"
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("not uploaded", result.stderr)

    def test_uploaded_null_digest(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        assert isinstance(assets, list)
        flat = assets[0]
        assert isinstance(flat, list)
        flat[0]["digest"] = None
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("no digest", result.stderr)

    def test_uploaded_digest_mismatch(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        assert isinstance(assets, list)
        flat = assets[0]
        assert isinstance(flat, list)
        flat[0]["digest"] = f"sha256:{'0' * 64}"
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("digest does not match", result.stderr)

    def test_uploaded_rejects_published_release(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        responses[f"repos/{REPO}/releases?per_page=100"] = [
            [release(RELEASE_ID, TAG, False, SHA)]
        ]
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly one draft", result.stderr)
        self.assert_no_write_calls()

    def test_uploaded_missing_bundle(self) -> None:
        bundle = self.root / "missing-bundle"
        self.set_responses(self.standard_responses(self.make_bundle()))
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("bundle is missing", result.stderr)

    def test_published_matches_remote(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        responses[f"repos/{REPO}/releases?per_page=100"] = [
            [release(RELEASE_ID, TAG, False, SHA)]
        ]
        responses[f"repos/{REPO}/releases/{RELEASE_ID}"] = release(RELEASE_ID, TAG, False, SHA)
        self.set_responses(responses)
        result = self.run_verify(
            "published",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_published_rejects_draft(self) -> None:
        bundle = self.make_bundle()
        self.set_responses(self.standard_responses(bundle))
        result = self.run_verify(
            "published",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("draft release still exists", result.stderr)


if __name__ == "__main__":
    unittest.main()

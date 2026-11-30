#!/usr/bin/env python3
"""Render the Valado Homebrew formula from one verified release bundle.

The release workflow owns clone, commit, and push. This updater owns strict
input checks, current-version decisions, deterministic formula rendering, and
one local file write under the caller-owned tap checkout.
"""

from __future__ import annotations

import argparse
import os
import re
import sys
import tempfile
from pathlib import Path

from release_bundle import (
    ARCHIVE_TARGETS,
    MANIFEST_NAME,
    SIGNATURE_NAME,
    bundle_entries,
    expected_archive_names,
    require_entry_set,
    verify_manifest,
)
from verification_support import VerificationError, fail, sha256_file

RELEASE_REPOSITORY = "soulcodex/valado"
RELEASE_BASE_URL = f"https://github.com/{RELEASE_REPOSITORY}/releases/download"
TEMPLATE_PATH = Path(__file__).with_name("homebrew_formula.rb.tmpl")
FORMULA_PATH = Path("Formula/valado.rb")

VERSION_TEXT = r"(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)"
TAG_PATTERN = re.compile(rf"^v(?P<version>{VERSION_TEXT})$")
FORMULA_URL_PATTERN = re.compile(
    rf'^      url "{re.escape(RELEASE_BASE_URL)}/v(?P<tag>{VERSION_TEXT})/'
    rf"valado_(?P<version>{VERSION_TEXT})_(?P<target>{'|'.join(ARCHIVE_TARGETS)})"
    r'\.tar\.gz"$',
    re.MULTILINE,
)
PLACEHOLDER_PATTERN = re.compile(r"\{\{[A-Z0-9_]+\}\}")


def canonical_version(tag: str) -> str:
    match = TAG_PATTERN.fullmatch(tag)
    if match is None:
        fail(f"release tag is not a strict canonical vX.Y.Z tag: {tag!r}")
    return match.group("version")


def verified_digests(bundle: Path, tag: str) -> dict[str, str]:
    archives = expected_archive_names(tag)
    expected_names = set(archives) | {MANIFEST_NAME, SIGNATURE_NAME}
    require_entry_set(
        bundle_entries(bundle),
        expected_names,
        "release bundle does not contain exactly six expected files",
    )
    manifest_digests = verify_manifest(bundle, archives)
    digests: dict[str, str] = {}
    for name in archives:
        actual = sha256_file(bundle / name)
        if actual != manifest_digests[name]:
            fail(f"archive digest does not match the checksum manifest: {name}")
        digests[name] = actual
    return digests


def formula_values(tag: str, version: str, digests: dict[str, str]) -> dict[str, str]:
    values: dict[str, str] = {}
    for target in ARCHIVE_TARGETS:
        name = f"valado_{version}_{target}.tar.gz"
        values[f"URL_{target.upper()}"] = f"{RELEASE_BASE_URL}/{tag}/{name}"
        values[f"SHA256_{target.upper()}"] = digests[name]
    return values


def render_formula(tag: str, version: str, digests: dict[str, str]) -> str:
    template = TEMPLATE_PATH.read_text(encoding="utf-8")
    values = formula_values(tag, version, digests)
    rendered = template
    for name in sorted(values):
        token = f"{{{{{name}}}}}"
        if token not in rendered:
            fail(f"formula template is missing placeholder: {name}")
        rendered = rendered.replace(token, values[name])
    unexpected = sorted(set(PLACEHOLDER_PATTERN.findall(rendered)))
    if unexpected:
        fail(f"formula template contains unknown placeholders: {unexpected}")
    return rendered


def read_existing(path: Path) -> bytes | None:
    if path.is_symlink():
        fail(f"formula path is a symlink: {path}")
    if not path.exists():
        return None
    if not path.is_file():
        fail(f"formula path is not a regular file: {path}")
    return path.read_bytes()


def existing_version(data: bytes) -> str:
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:
        fail("existing formula is not valid UTF-8")
    matches = FORMULA_URL_PATTERN.findall(text)
    if len(matches) != len(ARCHIVE_TARGETS):
        fail("existing formula must contain exactly four canonical release URLs")
    tags = {tag for tag, _, _ in matches}
    versions = {version for _, version, _ in matches}
    targets = {target for _, _, target in matches}
    if len(tags) != 1 or tags != versions or targets != set(ARCHIVE_TARGETS):
        fail("existing formula release URLs must share one canonical tag, version, and target set")
    return versions.pop()


def version_key(version: str) -> tuple[int, int, int]:
    parts = version.split(".")
    return int(parts[0]), int(parts[1]), int(parts[2])


def update_formula(path: Path, version: str, content: str) -> str:
    data = content.encode("utf-8")
    existing = read_existing(path)
    if existing is None:
        action = "created"
    else:
        current = existing_version(existing)
        candidate_key = version_key(version)
        current_key = version_key(current)
        if candidate_key < current_key:
            fail(f"tap formula version {current} is newer than release {version}")
        if candidate_key == current_key:
            if existing != data:
                fail(f"tap formula already has version {version} with different content")
            action = "unchanged"
        else:
            action = "updated"
    if action != "unchanged":
        write_formula(path, data)
    return action


def write_formula(path: Path, content: bytes) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    descriptor, temporary_name = tempfile.mkstemp(prefix=f".{path.name}.", dir=path.parent)
    temporary = Path(temporary_name)
    try:
        with os.fdopen(descriptor, "wb") as output:
            output.write(content)
        os.chmod(temporary, 0o644)
        os.replace(temporary, path)
    finally:
        temporary.unlink(missing_ok=True)


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--bundle", type=Path, required=True, help="verified published release bundle directory"
    )
    parser.add_argument("--tag", required=True, help="strict canonical release tag vX.Y.Z")
    parser.add_argument(
        "--tap-root", type=Path, required=True, help="tap checkout receiving Formula/valado.rb"
    )
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    try:
        version = canonical_version(args.tag)
        digests = verified_digests(args.bundle, args.tag)
        content = render_formula(args.tag, version, digests)
        action = update_formula(args.tap_root / FORMULA_PATH, version, content)
        print(f"{action} {FORMULA_PATH.as_posix()} {version}")
        return 0
    except VerificationError as error:
        print(f"homebrew_tap.py: {error}", file=sys.stderr)
    except OSError as error:
        print(f"homebrew_tap.py: required file failed: {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main())

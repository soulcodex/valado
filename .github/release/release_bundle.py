"""Local release bundle shape, manifest, and digest verification."""

from __future__ import annotations

import os
import re
from pathlib import Path

from release_contract import release_version
from release_gpg import verify_detached_signature
from verification_support import fail, sha256_file

MANIFEST_LINE_PATTERN = re.compile(r"^([0-9a-f]{64})  ([A-Za-z0-9._-]+)$")
MANIFEST_NAME = "SHA256SUMS"
SIGNATURE_NAME = "SHA256SUMS.sig"
ARCHIVE_TARGETS = (
    "darwin_amd64",
    "darwin_arm64",
    "linux_amd64",
    "linux_arm64",
)


def expected_archive_names(tag: str) -> list[str]:
    version = release_version(tag)
    return [f"valado_{version}_{target}.tar.gz" for target in ARCHIVE_TARGETS]


def verify_bundle(bundle: Path, tag: str, public_key: Path) -> dict[str, str]:
    expected_archives = expected_archive_names(tag)
    expected_names = set(expected_archives) | {MANIFEST_NAME, SIGNATURE_NAME}
    if bundle.is_symlink() or not bundle.is_dir():
        fail(f"bundle is missing or not a directory: {bundle}")
    with os.scandir(bundle) as iterator:
        entries = list(iterator)
    names = {entry.name for entry in entries}
    if len(entries) != len(expected_names) or names != expected_names:
        missing = sorted(expected_names - names)
        extra = sorted(names - expected_names)
        fail(f"bundle does not contain exactly the six expected files; missing={missing} extra={extra}")
    for entry in entries:
        if not entry.is_file(follow_symlinks=False):
            fail(f"bundle entry is not a regular file: {entry.name}")

    verify_detached_signature(
        public_key,
        bundle / MANIFEST_NAME,
        bundle / SIGNATURE_NAME,
    )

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

"""Local release bundle shape, manifest, digest, and archive-text verification."""

from __future__ import annotations

import os
import re
from pathlib import Path

from release_contract import release_version
from release_gpg import GpgCaptures, verify_detached_signature
from release_notices import verify_archive_go_texts
from release_typescript_archive import (
    TYPESCRIPT_ARCHIVE_PATTERN,
    TYPESCRIPT_TARGETS,
    TypeScriptArchiveFacts,
    verify_typescript_archive,
    verify_typescript_family,
)
from verification_support import fail, sha256_file

MANIFEST_LINE_PATTERN = re.compile(r"^([0-9a-f]{64})  ([A-Za-z0-9._-]+)$")
MANIFEST_NAME = "SHA256SUMS"
SIGNATURE_NAME = "SHA256SUMS.sig"
TYPESCRIPT_MANIFEST_NAME = "TYPESCRIPT_SHA256SUMS"
TYPESCRIPT_SIGNATURE_NAME = "TYPESCRIPT_SHA256SUMS.sig"
ARCHIVE_TARGETS = (
    "darwin_amd64",
    "darwin_arm64",
    "linux_amd64",
    "linux_arm64",
)
SNAPSHOT_ARCHIVE_PATTERN = re.compile(
    rf"^valado_(?P<version>[0-9A-Za-z][0-9A-Za-z.+-]*)_"
    rf"(?P<target>{'|'.join(ARCHIVE_TARGETS)})\.tar\.gz$"
)


def expected_archive_names(tag: str) -> list[str]:
    version = release_version(tag)
    return [f"valado_{version}_{target}.tar.gz" for target in ARCHIVE_TARGETS]


def bundle_entries(bundle: Path) -> list[os.DirEntry[str]]:
    if bundle.is_symlink() or not bundle.is_dir():
        fail(f"bundle is missing or not a directory: {bundle}")
    with os.scandir(bundle) as iterator:
        return list(iterator)


def require_entry_set(
    entries: list[os.DirEntry[str]],
    expected_names: set[str],
    description: str,
) -> None:
    names = {entry.name for entry in entries}
    if len(entries) != len(expected_names) or names != expected_names:
        missing = sorted(expected_names - names)
        extra = sorted(names - expected_names)
        fail(f"{description}; missing={missing} extra={extra}")
    for entry in entries:
        if not entry.is_file(follow_symlinks=False):
            fail(f"bundle entry is not a regular file: {entry.name}")


def verify_manifest(
    bundle: Path,
    expected_archives: list[str],
    manifest_name: str = MANIFEST_NAME,
) -> dict[str, str]:
    manifest = (bundle / manifest_name).read_text(encoding="utf-8")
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
    return manifest_digests


def verify_archives(
    bundle: Path,
    expected_archives: list[str],
    manifest_digests: dict[str, str],
) -> dict[str, str]:
    digests: dict[str, str] = {}
    for name in expected_archives:
        archive = bundle / name
        actual = sha256_file(archive)
        if actual != manifest_digests[name]:
            fail(f"archive digest does not match the checksum manifest: {name}")
        verify_archive_go_texts(archive)
        digests[name] = actual
    return digests


def verify_bundle(bundle: Path, tag: str, captures: GpgCaptures) -> dict[str, str]:
    expected_archives = expected_archive_names(tag)
    expected_names = set(expected_archives) | {MANIFEST_NAME, SIGNATURE_NAME}
    entries = bundle_entries(bundle)
    require_entry_set(
        entries, expected_names, "bundle does not contain exactly the six expected files"
    )
    verify_detached_signature(
        captures,
        MANIFEST_NAME,
        bundle / MANIFEST_NAME,
        bundle / SIGNATURE_NAME,
    )
    manifest_digests = verify_manifest(bundle, expected_archives)
    digests = verify_archives(bundle, expected_archives, manifest_digests)
    digests[MANIFEST_NAME] = sha256_file(bundle / MANIFEST_NAME)
    digests[SIGNATURE_NAME] = sha256_file(bundle / SIGNATURE_NAME)
    return digests


def verify_snapshot(bundle: Path) -> None:
    entries = bundle_entries(bundle)
    archives: dict[str, str] = {}
    versions: set[str] = set()
    for entry in entries:
        match = SNAPSHOT_ARCHIVE_PATTERN.fullmatch(entry.name)
        if match is None:
            continue
        target = match.group("target")
        if target in archives:
            fail(f"snapshot contains more than one archive for target: {target}")
        archives[target] = entry.name
        versions.add(match.group("version"))
    missing_targets = sorted(set(ARCHIVE_TARGETS) - set(archives))
    if missing_targets:
        fail(f"snapshot is missing target archives: {missing_targets}")
    if len(versions) != 1:
        fail("snapshot archives do not share one version")
    expected_names = set(archives.values()) | {MANIFEST_NAME}
    require_entry_set(
        entries, expected_names, "snapshot does not contain exactly the five expected files"
    )
    expected_archives = [archives[target] for target in ARCHIVE_TARGETS]
    manifest_digests = verify_manifest(bundle, expected_archives)
    verify_archives(bundle, expected_archives, manifest_digests)


def expected_typescript_archive_names(tag: str) -> list[str]:
    version = release_version(tag)
    return [f"valado-typescript_{version}_{target}.tar.gz" for target in TYPESCRIPT_TARGETS]


def verify_typescript_archives(
    bundle: Path,
    expected_archives: list[str],
    manifest_digests: dict[str, str],
    version: str,
) -> tuple[list[TypeScriptArchiveFacts], dict[str, str]]:
    facts: list[TypeScriptArchiveFacts] = []
    digests: dict[str, str] = {}
    for name in expected_archives:
        archive = bundle / name
        actual = sha256_file(archive)
        if actual != manifest_digests[name]:
            fail(f"typescript archive digest does not match the checksum manifest: {name}")
        facts.append(verify_typescript_archive(archive, version))
        digests[name] = actual
    return facts, digests


def verify_typescript_bundle(
    bundle: Path,
    tag: str,
    captures: GpgCaptures,
    expected_sha: str | None = None,
) -> dict[str, str]:
    version = release_version(tag)
    expected_archives = expected_typescript_archive_names(tag)
    expected_names = set(expected_archives) | {
        TYPESCRIPT_MANIFEST_NAME,
        TYPESCRIPT_SIGNATURE_NAME,
    }
    require_entry_set(
        bundle_entries(bundle),
        expected_names,
        "typescript bundle does not contain exactly the six expected files",
    )
    verify_detached_signature(
        captures,
        TYPESCRIPT_MANIFEST_NAME,
        bundle / TYPESCRIPT_MANIFEST_NAME,
        bundle / TYPESCRIPT_SIGNATURE_NAME,
    )
    manifest_digests = verify_manifest(bundle, expected_archives, TYPESCRIPT_MANIFEST_NAME)
    facts, digests = verify_typescript_archives(
        bundle, expected_archives, manifest_digests, version
    )
    verify_typescript_family(facts, expected_sha)
    digests[TYPESCRIPT_MANIFEST_NAME] = sha256_file(bundle / TYPESCRIPT_MANIFEST_NAME)
    digests[TYPESCRIPT_SIGNATURE_NAME] = sha256_file(bundle / TYPESCRIPT_SIGNATURE_NAME)
    return digests


def verify_typescript_snapshot(bundle: Path) -> None:
    entries = bundle_entries(bundle)
    archives: dict[str, str] = {}
    versions: set[str] = set()
    for entry in entries:
        match = TYPESCRIPT_ARCHIVE_PATTERN.fullmatch(entry.name)
        if match is None:
            continue
        target = match.group("target")
        if target in archives:
            fail(f"typescript snapshot contains more than one archive for target: {target}")
        archives[target] = entry.name
        versions.add(match.group("version"))
    missing_targets = sorted(set(TYPESCRIPT_TARGETS) - set(archives))
    if missing_targets:
        fail(f"typescript snapshot is missing target archives: {missing_targets}")
    if len(versions) != 1:
        fail("typescript snapshot archives do not share one version")
    expected_names = set(archives.values()) | {TYPESCRIPT_MANIFEST_NAME}
    require_entry_set(
        entries,
        expected_names,
        "typescript snapshot does not contain exactly the five expected files",
    )
    expected_archives = [archives[target] for target in TYPESCRIPT_TARGETS]
    manifest_digests = verify_manifest(bundle, expected_archives, TYPESCRIPT_MANIFEST_NAME)
    facts, _ = verify_typescript_archives(
        bundle, expected_archives, manifest_digests, versions.pop()
    )
    verify_typescript_family(facts, None)


def verify_release(
    core_bundle: Path,
    typescript_family: Path,
    tag: str,
    sha: str,
    captures: GpgCaptures,
) -> dict[str, str]:
    digests = verify_bundle(core_bundle, tag, captures)
    typescript_digests = verify_typescript_bundle(typescript_family, tag, captures, sha)
    overlap = set(digests) & set(typescript_digests)
    if overlap:
        fail(f"core and typescript families share asset names: {sorted(overlap)}")
    digests.update(typescript_digests)
    return digests

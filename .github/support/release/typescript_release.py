#!/usr/bin/env python3
"""Package one target and assemble the closed TypeScript collector release family.

The packager reads trusted, already-prepared inputs and writes a new owned
directory. It does not fetch, execute, sign, publish, install, or repair.
"""

from __future__ import annotations

import argparse
import hashlib
import shutil
import sys
from dataclasses import dataclass
from pathlib import Path

from release_bundle import (
    TYPESCRIPT_MANIFEST_NAME,
    bundle_entries,
    expected_typescript_archive_names,
    require_entry_set,
    verify_typescript_snapshot,
)
from release_contract import (
    CARGO_LOCK,
    CARGO_MANIFEST,
    release_version,
    require_table,
    require_table_list,
    validate_tag_sha,
    verify_source_cohort,
)
from release_notices import require_regular_file
from release_typescript_archive import (
    BINARY_MEMBER,
    BUILD_MEMBER,
    PROFILE_MEMBER,
    ROOT_MEMBERS,
    TYPESCRIPT_BUILD_SCHEMA,
    TYPESCRIPT_COLLECTOR,
    TYPESCRIPT_PROFILE,
    TYPESCRIPT_PROFILE_SCHEMA,
    TYPESCRIPT_PROTOCOL,
    TYPESCRIPT_TARGETS,
    TypeScriptArchiveFacts,
    serialize_json,
    typescript_archive_name,
    verify_typescript_archive,
    verify_typescript_family,
    write_typescript_archive,
)
from release_typescript_notices import (
    RUST_TOOLCHAIN,
    TYPESCRIPT_NOTICE_PATH,
    build_typescript_inventory,
)
from verification_support import (
    VerificationError,
    fail,
    load_json_object,
    sha256_file,
)

EXPECTED_ROOT = "valado-typescript-collector"


@dataclass(frozen=True, slots=True)
class ArchiveInputs:
    source: Path
    binary: Path
    version: str
    target: str
    sha: str
    inventory_bytes: bytes
    text_files: dict[str, Path]


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    subparsers = parser.add_subparsers(dest="command", required=True)
    package = subparsers.add_parser("package", help="package one built collector target")
    package.add_argument("--tag", required=True)
    package.add_argument("--sha", required=True)
    package.add_argument("--target", required=True, choices=sorted(TYPESCRIPT_TARGETS))
    package.add_argument("--source", type=Path, required=True)
    package.add_argument("--binary", type=Path, required=True)
    package.add_argument("--metadata", type=Path, required=True)
    package.add_argument("--rust-docs", type=Path, required=True)
    package.add_argument("--rust-manifest", type=Path, required=True)
    package.add_argument("--supplier-texts", type=Path, required=True)
    package.add_argument("--output", type=Path, required=True)
    manifest = subparsers.add_parser("manifest", help="assemble four built collector archives")
    manifest.add_argument("--archives", type=Path, required=True)
    manifest.add_argument("--source", type=Path, required=True)
    manifest.add_argument("--tag", required=True)
    manifest.add_argument("--sha", required=True)
    manifest.add_argument("--output", type=Path, required=True)
    return parser


def require_new_directory(path: Path) -> None:
    if path.exists() or path.is_symlink():
        fail(f"output directory already exists or is ambiguous: {path}")


def metadata_root(metadata: dict[str, object], version: str, source: Path) -> dict[str, object]:
    resolve = require_table(metadata.get("resolve"), "Cargo metadata resolve")
    root_id = resolve.get("root")
    package = None
    for entry in require_table_list(metadata.get("packages"), "Cargo metadata packages"):
        table = require_table(entry, "Cargo metadata package")
        if table.get("id") == root_id:
            package = table
            break
    if package is None:
        fail("Cargo metadata has no package for the resolve root")
    if package.get("name") != EXPECTED_ROOT or package.get("version") != version:
        fail("Cargo metadata root package does not match the release cohort")
    manifest_path = package.get("manifest_path")
    if not isinstance(manifest_path, str):
        fail("Cargo metadata root package has no manifest path")
    if Path(manifest_path).resolve() != (source / CARGO_MANIFEST).resolve():
        fail("Cargo metadata root manifest does not match the packaged source")
    return package


def archive_members(inputs: ArchiveInputs) -> list[tuple[str, bytes, int]]:
    os_name, arch, triple = TYPESCRIPT_TARGETS[inputs.target]
    profile: dict[str, object] = {
        "schema": TYPESCRIPT_PROFILE_SCHEMA,
        "protocol": TYPESCRIPT_PROTOCOL,
        "profile": TYPESCRIPT_PROFILE,
        "coreVersion": f"v{inputs.version}",
        "buildID": f"{TYPESCRIPT_COLLECTOR}/{inputs.version}",
        "lockSHA256": sha256_file(inputs.source / CARGO_LOCK),
        "target": {"os": os_name, "arch": arch},
        "executableSHA256": sha256_file(inputs.binary),
    }
    build: dict[str, object] = {
        "schema": TYPESCRIPT_BUILD_SCHEMA,
        "sourceSHA": inputs.sha,
        "manifestSHA256": sha256_file(inputs.source / CARGO_MANIFEST),
        "rustToolchain": RUST_TOOLCHAIN,
        "targetTriple": triple,
        "defaultFeatures": True,
        "selectedFeatures": [],
        "noticeInventorySHA256": hashlib.sha256(inputs.inventory_bytes).hexdigest(),
    }
    members: list[tuple[str, bytes, int]] = [
        (BINARY_MEMBER, inputs.binary.read_bytes(), 0o755),
        (PROFILE_MEMBER, serialize_json(profile), 0o644),
        (BUILD_MEMBER, serialize_json(build), 0o644),
        (TYPESCRIPT_NOTICE_PATH, inputs.inventory_bytes, 0o644),
    ]
    for name in ROOT_MEMBERS:
        path = inputs.source / name
        require_regular_file(path, f"release source {name}")
        members.append((name, path.read_bytes(), 0o644))
    for archive_path, path in sorted(inputs.text_files.items()):
        members.append((archive_path, path.read_bytes(), 0o644))
    return members


def run_package(args: argparse.Namespace) -> None:
    version = release_version(args.tag)
    validate_tag_sha(args.tag, args.sha)
    source = args.source.resolve()
    binary = args.binary
    output = args.output
    verify_source_cohort(args.tag, source)
    require_new_directory(output)
    require_regular_file(binary, "prepared collector")
    metadata = load_json_object(args.metadata, "Cargo metadata")
    metadata_root(metadata, version, source)
    inventory_bytes, text_files = build_typescript_inventory(
        metadata,
        args.supplier_texts,
        args.rust_docs,
        args.rust_manifest,
        TYPESCRIPT_TARGETS[args.target][2],
    )
    members = archive_members(
        ArchiveInputs(
            source=source,
            binary=binary,
            version=version,
            target=args.target,
            sha=args.sha,
            inventory_bytes=inventory_bytes,
            text_files=text_files,
        )
    )
    output.mkdir(parents=True, exist_ok=False)
    archive = output / typescript_archive_name(version, args.target)
    write_typescript_archive(archive, members)
    verify_typescript_archive(archive, version, args.sha)
    print(archive)


def run_manifest(args: argparse.Namespace) -> None:
    version = release_version(args.tag)
    validate_tag_sha(args.tag, args.sha)
    verify_source_cohort(args.tag, args.source)
    expected = expected_typescript_archive_names(args.tag)
    require_new_directory(args.output)
    entries = bundle_entries(args.archives)
    require_entry_set(
        entries,
        set(expected),
        "typescript input directory does not contain exactly the four expected archives",
    )
    facts: list[TypeScriptArchiveFacts] = []
    for name in expected:
        archive = args.archives / name
        facts.append(verify_typescript_archive(archive, version, args.sha))
    verify_typescript_family(facts, args.sha)
    manifest_sha = sha256_file(args.source / CARGO_MANIFEST)
    lock_sha = sha256_file(args.source / CARGO_LOCK)
    for fact in facts:
        if fact.manifest_sha != manifest_sha or fact.lock_sha != lock_sha:
            fail(f"typescript archive recipe does not match the released checkout: {fact.target}")
    args.output.mkdir(parents=True, exist_ok=False)
    for name in expected:
        shutil.copyfile(args.archives / name, args.output / name)
    lines = [f"{sha256_file(args.output / name)}  {name}" for name in expected]
    (args.output / TYPESCRIPT_MANIFEST_NAME).write_text("\n".join(lines) + "\n", encoding="utf-8")
    verify_typescript_snapshot(args.output)
    print(args.output)


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    try:
        if args.command == "package":
            run_package(args)
        else:
            run_manifest(args)
        return 0
    except VerificationError as error:
        print(f"typescript_release.py: {error}", file=sys.stderr)
    except OSError as error:
        print(f"typescript_release.py: required file operation failed: {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main())

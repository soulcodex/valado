#!/usr/bin/env python3
"""Package one target and assemble the closed TypeScript collector release family.

The packager reads trusted, already-prepared inputs and writes a new owned
directory. It does not fetch, execute, sign, publish, install, or repair.
"""

from __future__ import annotations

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
    validate_tag_sha,
    verify_source_cohort,
)
from release_notices import require_regular_file
from release_typescript_archive import (
    BINARY_MEMBER,
    BUILD_MEMBER,
    PROFILE_MEMBER,
    ROOT_MEMBERS,
    TYPESCRIPT_BUILD_SCHEMA_V2,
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
    read_prepared_notices,
    rust_library_texts,
)
from typescript_arguments import ManifestArguments, PackageArguments, parse_arguments
from verification_support import VerificationError, fail, sha256_file


@dataclass(frozen=True, slots=True)
class ArchiveInputs:
    source: Path
    binary: Path
    version: str
    target: str
    sha: str
    notices_bytes: bytes
    rust_texts: dict[str, bytes]


def require_new_directory(path: Path) -> None:
    if path.exists() or path.is_symlink():
        fail(f"output directory already exists or is ambiguous: {path}")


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
        "schema": TYPESCRIPT_BUILD_SCHEMA_V2,
        "sourceSHA": inputs.sha,
        "manifestSHA256": sha256_file(inputs.source / CARGO_MANIFEST),
        "rustToolchain": RUST_TOOLCHAIN,
        "targetTriple": triple,
        "defaultFeatures": True,
        "selectedFeatures": [],
        "noticeSHA256": hashlib.sha256(inputs.notices_bytes).hexdigest(),
    }
    members: list[tuple[str, bytes, int]] = [
        (BINARY_MEMBER, inputs.binary.read_bytes(), 0o755),
        (PROFILE_MEMBER, serialize_json(profile), 0o644),
        (BUILD_MEMBER, serialize_json(build), 0o644),
        (TYPESCRIPT_NOTICE_PATH, inputs.notices_bytes, 0o644),
    ]
    for name in ROOT_MEMBERS:
        path = inputs.source / name
        require_regular_file(path, f"release source {name}")
        members.append((name, path.read_bytes(), 0o644))
    for archive_path, content in sorted(inputs.rust_texts.items()):
        members.append((archive_path, content, 0o644))
    return members


def run_package(args: PackageArguments) -> None:
    version = release_version(args.tag)
    validate_tag_sha(args.tag, args.sha)
    source = args.source.resolve()
    binary = args.binary
    output = args.output
    verify_source_cohort(args.tag, source)
    require_new_directory(output)
    require_regular_file(binary, "prepared collector")
    notices_bytes = read_prepared_notices(args.notices)
    rust_texts = rust_library_texts(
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
            notices_bytes=notices_bytes,
            rust_texts=rust_texts,
        )
    )
    output.mkdir(parents=True, exist_ok=False)
    archive = output / typescript_archive_name(version, args.target)
    write_typescript_archive(archive, members)
    verify_typescript_archive(archive, version, args.sha)
    print(archive)


def run_manifest(args: ManifestArguments) -> None:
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
    args = parse_arguments(argv, __doc__)
    try:
        if isinstance(args, PackageArguments):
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

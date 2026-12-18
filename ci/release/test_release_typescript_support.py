"""Shared TypeScript collector archive, notice and packager fixtures."""

from __future__ import annotations

import hashlib
import io
import subprocess
import sys
import tarfile
from dataclasses import dataclass
from pathlib import Path

from release_typescript_archive import (
    BINARY_MEMBER,
    BUILD_MEMBER,
    PROFILE_MEMBER,
    ROOT_MEMBERS,
    TYPESCRIPT_BUILD_SCHEMA_V1,
    TYPESCRIPT_BUILD_SCHEMA_V2,
    TYPESCRIPT_COLLECTOR,
    TYPESCRIPT_LEGACY_NOTICE_PATH,
    TYPESCRIPT_PROFILE,
    TYPESCRIPT_PROFILE_SCHEMA,
    TYPESCRIPT_PROTOCOL,
    TYPESCRIPT_TARGETS,
    serialize_json,
    typescript_archive_name,
    write_typescript_archive,
)
from release_typescript_notice_parse import TYPESCRIPT_NOTICE_SCHEMA
from release_typescript_notices import (
    RUST_LIBRARY_PATHS,
    RUST_TOOLCHAIN,
    TYPESCRIPT_NOTICE_PATH,
)
from test_release_fixtures import ROOT, SHA, TAG, TARGETS
from test_release_support import file_digest

VERSION = "0.1.0"
TYPESCRIPT_RELEASE = ROOT / "ci" / "release" / "typescript_release.py"
DEP_TEXT = b"dep license text\n"
RUST_TEXT = b"rust library copyright\n"
DEP_TEXT_PATH = "third_party/licenses/rust/dep-1.0.0/LICENSE"
RUST_TEXT_PATH = f"third_party/licenses/rust/rust-{RUST_TOOLCHAIN}/COPYRIGHT-library.html"
NOTICES_MD = b"# Third-party Rust notices\n\nGenerated notices fixture.\n"


@dataclass(frozen=True, slots=True)
class RecipeHashes:
    manifest: str = "c" * 64
    lock: str = "a" * 64


@dataclass(frozen=True, slots=True)
class TypeScriptMemberOptions:
    version: str = VERSION
    legacy: bool = False
    notices: bytes | None = None
    binary: bytes | None = None
    hashes: RecipeHashes = RecipeHashes()


def legacy_inventory_bytes() -> bytes:
    inventory: dict[str, object] = {
        "schema": TYPESCRIPT_NOTICE_SCHEMA,
        "rustLibrary": {
            "version": RUST_TOOLCHAIN,
            "manifestSHA256": "0" * 64,
            "texts": [{"path": RUST_TEXT_PATH, "sha256": hashlib.sha256(RUST_TEXT).hexdigest()}],
        },
        "packages": [
            {
                "name": "dep",
                "version": "1.0.0",
                "license": "MIT",
                "repository": "https://example.test/dep",
                "roles": ["normal"],
                "features": [],
                "texts": [{"path": DEP_TEXT_PATH, "sha256": hashlib.sha256(DEP_TEXT).hexdigest()}],
            }
        ],
    }
    return serialize_json(inventory)


def typescript_members(
    target: str,
    source_sha: str = SHA,
    *,
    options: TypeScriptMemberOptions = TypeScriptMemberOptions(),
) -> list[tuple[str, bytes, int]]:
    os_name, arch, triple = TYPESCRIPT_TARGETS[target]
    version = options.version
    executable = options.binary if options.binary is not None else f"binary-{target}".encode()
    hashes = options.hashes
    profile: dict[str, object] = {
        "schema": TYPESCRIPT_PROFILE_SCHEMA,
        "protocol": TYPESCRIPT_PROTOCOL,
        "profile": TYPESCRIPT_PROFILE,
        "coreVersion": f"v{version}",
        "buildID": f"{TYPESCRIPT_COLLECTOR}/{version}",
        "lockSHA256": hashes.lock,
        "target": {"os": os_name, "arch": arch},
        "executableSHA256": hashlib.sha256(executable).hexdigest(),
    }
    if options.legacy:
        inventory = legacy_inventory_bytes()
        build: dict[str, object] = {
            "schema": TYPESCRIPT_BUILD_SCHEMA_V1,
            "sourceSHA": source_sha,
            "manifestSHA256": hashes.manifest,
            "rustToolchain": RUST_TOOLCHAIN,
            "targetTriple": triple,
            "defaultFeatures": True,
            "selectedFeatures": [],
            "noticeInventorySHA256": hashlib.sha256(inventory).hexdigest(),
        }
        members = [
            (BINARY_MEMBER, executable, 0o755),
            (PROFILE_MEMBER, serialize_json(profile), 0o644),
            (BUILD_MEMBER, serialize_json(build), 0o644),
            (TYPESCRIPT_LEGACY_NOTICE_PATH, inventory, 0o644),
        ]
        members.extend((name, f"{name} text\n".encode(), 0o644) for name in ROOT_MEMBERS)
        members.extend([(DEP_TEXT_PATH, DEP_TEXT, 0o644), (RUST_TEXT_PATH, RUST_TEXT, 0o644)])
        return members
    notices = options.notices if options.notices is not None else NOTICES_MD
    build = {
        "schema": TYPESCRIPT_BUILD_SCHEMA_V2,
        "sourceSHA": source_sha,
        "manifestSHA256": hashes.manifest,
        "rustToolchain": RUST_TOOLCHAIN,
        "targetTriple": triple,
        "defaultFeatures": True,
        "selectedFeatures": [],
        "noticeSHA256": hashlib.sha256(notices).hexdigest(),
    }
    members = [
        (BINARY_MEMBER, executable, 0o755),
        (PROFILE_MEMBER, serialize_json(profile), 0o644),
        (BUILD_MEMBER, serialize_json(build), 0o644),
        (TYPESCRIPT_NOTICE_PATH, notices, 0o644),
    ]
    members.extend((name, f"{name} text\n".encode(), 0o644) for name in ROOT_MEMBERS)
    members.extend((path, RUST_TEXT, 0o644) for path in RUST_LIBRARY_PATHS)
    return members


def write_family(
    directory: Path,
    source_sha: str = SHA,
    *,
    version: str = VERSION,
    with_manifest: bool = True,
    hashes: RecipeHashes = RecipeHashes(),
) -> Path:
    options = TypeScriptMemberOptions(version=version, hashes=hashes)
    return write_family_options(directory, source_sha, options, with_manifest=with_manifest)


def write_legacy_family(
    directory: Path,
    source_sha: str = SHA,
    *,
    version: str = VERSION,
    with_manifest: bool = True,
) -> Path:
    options = TypeScriptMemberOptions(version=version, legacy=True)
    return write_family_options(directory, source_sha, options, with_manifest=with_manifest)


def write_family_options(
    directory: Path,
    source_sha: str,
    options: TypeScriptMemberOptions,
    *,
    with_manifest: bool,
) -> Path:
    directory.mkdir(parents=True, exist_ok=False)
    for target in TYPESCRIPT_TARGETS:
        name = typescript_archive_name(options.version, target)
        write_typescript_archive(
            directory / name,
            typescript_members(target, source_sha, options=options),
        )
    if with_manifest:
        refresh_manifest(directory, options.version)
    return directory


def write_raw_archive(path: Path, members: list[tuple[str, bytes, int]]) -> None:
    with tarfile.open(path, mode="w:gz") as archive:
        for name, data, mode in members:
            info = tarfile.TarInfo(name)
            info.size = len(data)
            info.mode = mode
            archive.addfile(info, io.BytesIO(data))


def refresh_manifest(directory: Path, version: str = VERSION) -> None:
    names = [typescript_archive_name(version, target) for target in TARGETS]
    lines = [f"{file_digest(directory / name)}  {name}" for name in names]
    (directory / "TYPESCRIPT_SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="utf-8")


def rewrite_members(path: Path, members: list[tuple[str, bytes, int]]) -> None:
    path.unlink()
    write_typescript_archive(path, members)


def replace_member(
    members: list[tuple[str, bytes, int]], name: str, data: bytes
) -> list[tuple[str, bytes, int]]:
    return [(entry, data if entry == name else value, mode) for entry, value, mode in members]


def run_packager(arguments: list[str]) -> subprocess.CompletedProcess[str]:
    return subprocess.run(  # noqa: S603 - current interpreter runs repo packager
        [sys.executable, str(TYPESCRIPT_RELEASE), *arguments],
        cwd=ROOT,
        check=False,
        capture_output=True,
        text=True,
    )


def run_manifest(archives: Path, source: Path, output: Path) -> subprocess.CompletedProcess[str]:
    return run_packager(
        [
            "manifest",
            "--archives",
            str(archives),
            "--source",
            str(source),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--output",
            str(output),
        ]
    )

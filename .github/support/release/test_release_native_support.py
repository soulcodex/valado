"""Shared native archive, notice inventory and packager fixtures."""

from __future__ import annotations

import hashlib
import io
import subprocess
import sys
import tarfile
from dataclasses import dataclass
from pathlib import Path

from release_native_archive import (
    BINARY_MEMBER,
    BUILD_MEMBER,
    NATIVE_BUILD_SCHEMA,
    NATIVE_COLLECTOR,
    NATIVE_PROFILE,
    NATIVE_PROFILE_SCHEMA,
    NATIVE_PROTOCOL,
    NATIVE_TARGETS,
    PROFILE_MEMBER,
    ROOT_MEMBERS,
    native_archive_name,
    serialize_json,
    write_native_archive,
)
from release_native_notices import NATIVE_NOTICE_PATH, NATIVE_NOTICE_SCHEMA, RUST_TOOLCHAIN
from test_release_fixtures import ROOT, SHA, TAG, TARGETS
from test_release_support import file_digest

VERSION = "0.1.0"
NATIVE_RELEASE = ROOT / ".github/support/release/native_release.py"
DEP_TEXT = b"dep license text\n"
RUST_TEXT = b"rust library copyright\n"
DEP_TEXT_PATH = "third_party/licenses/rust/dep-1.0.0/LICENSE"
RUST_TEXT_PATH = f"third_party/licenses/rust/rust-{RUST_TOOLCHAIN}/COPYRIGHT-library.html"


@dataclass(frozen=True, slots=True)
class RecipeHashes:
    manifest: str = "c" * 64
    lock: str = "a" * 64


def inventory_bytes() -> bytes:
    inventory: dict[str, object] = {
        "schema": NATIVE_NOTICE_SCHEMA,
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


def native_members(
    target: str,
    source_sha: str = SHA,
    *,
    inventory: bytes | None = None,
    binary: bytes | None = None,
    hashes: RecipeHashes = RecipeHashes(),
) -> list[tuple[str, bytes, int]]:
    os_name, arch, triple = NATIVE_TARGETS[target]
    data = inventory if inventory is not None else inventory_bytes()
    executable = binary if binary is not None else f"binary-{target}".encode()
    profile: dict[str, object] = {
        "schema": NATIVE_PROFILE_SCHEMA,
        "protocol": NATIVE_PROTOCOL,
        "profile": NATIVE_PROFILE,
        "coreVersion": f"v{VERSION}",
        "buildID": f"{NATIVE_COLLECTOR}/{VERSION}",
        "lockSHA256": hashes.lock,
        "target": {"os": os_name, "arch": arch},
        "executableSHA256": hashlib.sha256(executable).hexdigest(),
    }
    build: dict[str, object] = {
        "schema": NATIVE_BUILD_SCHEMA,
        "sourceSHA": source_sha,
        "manifestSHA256": hashes.manifest,
        "rustToolchain": RUST_TOOLCHAIN,
        "targetTriple": triple,
        "defaultFeatures": True,
        "selectedFeatures": [],
        "noticeInventorySHA256": hashlib.sha256(data).hexdigest(),
    }
    members = [
        (BINARY_MEMBER, executable, 0o755),
        (PROFILE_MEMBER, serialize_json(profile), 0o644),
        (BUILD_MEMBER, serialize_json(build), 0o644),
        (NATIVE_NOTICE_PATH, data, 0o644),
    ]
    members.extend((name, f"{name} text\n".encode(), 0o644) for name in ROOT_MEMBERS)
    members.extend(
        [
            (DEP_TEXT_PATH, DEP_TEXT, 0o644),
            (RUST_TEXT_PATH, RUST_TEXT, 0o644),
        ]
    )
    return members


def write_family(
    directory: Path,
    source_sha: str = SHA,
    *,
    version: str = VERSION,
    with_manifest: bool = True,
    hashes: RecipeHashes = RecipeHashes(),
) -> Path:
    directory.mkdir(parents=True, exist_ok=False)
    for target in NATIVE_TARGETS:
        name = native_archive_name(version, target)
        write_native_archive(
            directory / name,
            native_members(target, source_sha, hashes=hashes),
        )
    if with_manifest:
        refresh_manifest(directory, version)
    return directory


def write_raw_archive(path: Path, members: list[tuple[str, bytes, int]]) -> None:
    with tarfile.open(path, mode="w:gz") as archive:
        for name, data, mode in members:
            info = tarfile.TarInfo(name)
            info.size = len(data)
            info.mode = mode
            archive.addfile(info, io.BytesIO(data))


def refresh_manifest(directory: Path, version: str = VERSION) -> None:
    names = [native_archive_name(version, target) for target in TARGETS]
    lines = [f"{file_digest(directory / name)}  {name}" for name in names]
    (directory / "TYPESCRIPT_SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="utf-8")


def rewrite_members(path: Path, members: list[tuple[str, bytes, int]]) -> None:
    path.unlink()
    write_native_archive(path, members)


def replace_member(
    members: list[tuple[str, bytes, int]], name: str, data: bytes
) -> list[tuple[str, bytes, int]]:
    return [(entry, data if entry == name else value, mode) for entry, value, mode in members]


def run_packager(arguments: list[str]) -> subprocess.CompletedProcess[str]:
    return subprocess.run(  # noqa: S603 - current interpreter runs repo packager
        [sys.executable, str(NATIVE_RELEASE), *arguments],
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

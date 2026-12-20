"""Read and write the closed TypeScript collector archive layout."""

from __future__ import annotations

import gzip
import hashlib
import io
import json
import os
import re
import tarfile
from dataclasses import dataclass
from pathlib import Path
from typing import cast

from release_typescript_notice_parse import parse_typescript_inventory
from release_typescript_notices import RUST_LIBRARY_PATHS, RUST_TOOLCHAIN, TYPESCRIPT_NOTICE_PATH
from verification_support import fail, parse_json_object, require_exact_keys

TYPESCRIPT_PROFILE_SCHEMA = "valado-typescript-profile/v1"
TYPESCRIPT_PROTOCOL = "valado-typescript-facts/v1"
TYPESCRIPT_PROFILE = "oxc-static-v2"
TYPESCRIPT_BUILD_SCHEMA_V1 = "valado-typescript-build/v1"
TYPESCRIPT_BUILD_SCHEMA_V2 = "valado-typescript-build/v2"
TYPESCRIPT_COLLECTOR = "valado-typescript-collector"
TYPESCRIPT_TARGETS = {
    "darwin_amd64": ("darwin", "amd64", "x86_64-apple-darwin"),
    "darwin_arm64": ("darwin", "arm64", "aarch64-apple-darwin"),
    "linux_amd64": ("linux", "amd64", "x86_64-unknown-linux-gnu"),
    "linux_arm64": ("linux", "arm64", "aarch64-unknown-linux-gnu"),
}
TYPESCRIPT_ARCHIVE_PATTERN = re.compile(
    rf"^valado-typescript_(?P<version>[0-9A-Za-z][0-9A-Za-z.+-]*)_"
    rf"(?P<target>{'|'.join(TYPESCRIPT_TARGETS)})\.tar\.gz$"
)
BINARY_MEMBER = "bin/valado-typescript-collector"
PROFILE_MEMBER = "profile.json"
BUILD_MEMBER = "build.json"
TYPESCRIPT_LEGACY_NOTICE_PATH = "third_party/notices.json"
ROOT_MEMBERS = ("LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md")
ARCHIVE_MEMBERS = frozenset({BINARY_MEMBER, PROFILE_MEMBER, BUILD_MEMBER, *ROOT_MEMBERS})
V1_BASE_MEMBERS = ARCHIVE_MEMBERS | frozenset({TYPESCRIPT_LEGACY_NOTICE_PATH})
V2_BASE_MEMBERS = ARCHIVE_MEMBERS | frozenset({TYPESCRIPT_NOTICE_PATH})
PROFILE_KEYS = frozenset(
    ("schema protocol profile coreVersion buildID lockSHA256 target executableSHA256").split()
)
COMMON_BUILD_KEYS = frozenset(
    {"schema", "sourceSHA", "manifestSHA256", "rustToolchain", "targetTriple"}
    | {"defaultFeatures", "selectedFeatures"}
)
BUILD_KEYS_V1 = COMMON_BUILD_KEYS | frozenset({"noticeInventorySHA256"})
BUILD_KEYS_V2 = COMMON_BUILD_KEYS | frozenset({"noticeSHA256"})
MEMBER_NAME_PATTERN = re.compile(r"^[A-Za-z0-9_.+-]+(?:/[A-Za-z0-9_.+-]+)*$")
SHA_PATTERN = re.compile(r"^[0-9a-f]{40,64}$")
HEX64_PATTERN = re.compile(r"^[0-9a-f]{64}$")


@dataclass(frozen=True, slots=True)
class TypeScriptArchiveFacts:
    """Cross-archive identity required before a TypeScript family is retained."""

    target: str
    source_sha: str
    manifest_sha: str
    lock_sha: str
    toolchain: str
    default_features: bool
    selected_features: tuple[str, ...]


def typescript_archive_name(version: str, target: str) -> str:
    if target not in TYPESCRIPT_TARGETS:
        fail(f"unknown typescript target: {target!r}")
    return f"valado-typescript_{version}_{target}.tar.gz"


def archive_identity(archive: Path, version: str | None = None) -> tuple[str, str]:
    match = TYPESCRIPT_ARCHIVE_PATTERN.fullmatch(archive.name)
    if match is None:
        fail(f"typescript archive name is not the fixed family name: {archive.name!r}")
    if version is not None and match.group("version") != version:
        fail(f"typescript archive version does not match the release tag: {archive.name!r}")
    return match.group("version"), match.group("target")


def serialize_json(value: dict[str, object]) -> bytes:
    return (json.dumps(value, indent=2, sort_keys=True) + "\n").encode()


def read_members(archive: Path) -> dict[str, bytes]:
    try:
        with tarfile.open(archive, mode="r:gz") as source:
            members: dict[str, bytes] = {}
            for member in source.getmembers():
                verify_member_name(member.name)
                if not member.isfile():
                    fail(f"typescript archive member is not a regular file: {member.name}")
                if member.name == BINARY_MEMBER and not member.mode & 0o111:
                    fail("typescript collector binary is not executable")
                if member.name in members:
                    fail(f"typescript archive contains a duplicate member: {member.name}")
                extracted = source.extractfile(member)
                if extracted is None:
                    fail(f"typescript archive member cannot be read: {member.name}")
                with extracted:
                    members[member.name] = extracted.read()
            return members
    except (EOFError, OSError, tarfile.TarError) as error:
        fail(f"typescript archive cannot be read as tar.gz: {archive.name}: {error}")


def verify_member_name(name: str) -> None:
    segments = name.split("/")
    if not MEMBER_NAME_PATTERN.fullmatch(name) or any(part in {"", ".", ".."} for part in segments):
        fail(f"typescript archive contains an unsafe member path: {name!r}")


def member(members: dict[str, bytes], name: str) -> bytes:
    value = members.get(name)
    if value is None:
        fail(f"typescript archive is missing member: {name}")
    return value


def verify_typescript_archive(
    archive: Path,
    version: str | None = None,
    expected_source_sha: str | None = None,
) -> TypeScriptArchiveFacts:
    archive_version, target = archive_identity(archive, version)
    members = read_members(archive)
    profile = parse_json_object(member(members, PROFILE_MEMBER), "typescript profile")
    lock_sha = verify_profile(profile, archive_version, target, member(members, BINARY_MEMBER))
    build = parse_json_object(member(members, BUILD_MEMBER), "typescript build provenance")
    schema = build.get("schema")
    known_schemas = (TYPESCRIPT_BUILD_SCHEMA_V1, TYPESCRIPT_BUILD_SCHEMA_V2)
    if not isinstance(schema, str) or schema not in known_schemas:
        fail("typescript build provenance schema is incompatible")
    source_sha, manifest_sha, default_features, selected_features = verify_notice(
        members, build, target, schema
    )
    if expected_source_sha is not None and source_sha != expected_source_sha:
        fail("typescript build provenance source SHA does not match the release source")
    return TypeScriptArchiveFacts(
        target=target,
        source_sha=source_sha,
        manifest_sha=manifest_sha,
        lock_sha=lock_sha,
        toolchain=RUST_TOOLCHAIN,
        default_features=default_features,
        selected_features=selected_features,
    )


def verify_notice(
    members: dict[str, bytes],
    build: dict[str, object],
    target: str,
    schema: str,
) -> tuple[str, str, bool, tuple[str, ...]]:
    legacy = schema == TYPESCRIPT_BUILD_SCHEMA_V1
    notice_path = TYPESCRIPT_LEGACY_NOTICE_PATH if legacy else TYPESCRIPT_NOTICE_PATH
    keys = BUILD_KEYS_V1 if legacy else BUILD_KEYS_V2
    digest_key = "noticeInventorySHA256" if legacy else "noticeSHA256"
    digest_label = "notice-inventory" if legacy else "notice"
    notice_bytes = member(members, notice_path)
    if not notice_bytes:
        fail(f"typescript archive {digest_label} is empty")
    facts = verify_build(build, schema, keys, target)
    if build.get(digest_key) != hashlib.sha256(notice_bytes).hexdigest():
        fail(f"typescript build provenance {digest_label} digest does not match")
    if legacy:
        text_digests = parse_typescript_inventory(notice_bytes)
        verify_member_closure(members, set(V1_BASE_MEMBERS) | set(text_digests))
        for name, digest in text_digests.items():
            if hashlib.sha256(members[name]).hexdigest() != digest:
                fail(f"typescript archive supplier text digest does not match: {name}")
        return facts
    verify_member_closure(members, set(V2_BASE_MEMBERS) | set(RUST_LIBRARY_PATHS))
    for name in RUST_LIBRARY_PATHS:
        if not members[name]:
            fail(f"typescript archive Rust library text is empty: {name}")
    return facts


def verify_member_closure(members: dict[str, bytes], expected: set[str]) -> None:
    if set(members) != expected:
        missing = sorted(expected - set(members))
        extra = sorted(set(members) - expected)
        fail(f"typescript archive member set is not closed: missing={missing} extra={extra}")


def verify_profile(profile: dict[str, object], version: str, target: str, binary: bytes) -> str:
    require_exact_keys(profile, PROFILE_KEYS, "typescript profile")
    os_name, arch, _ = TYPESCRIPT_TARGETS[target]
    if (
        profile.get("schema") != TYPESCRIPT_PROFILE_SCHEMA
        or profile.get("protocol") != TYPESCRIPT_PROTOCOL
        or profile.get("profile") != TYPESCRIPT_PROFILE
    ):
        fail("typescript profile schema, protocol or profile is incompatible")
    if profile.get("coreVersion") != f"v{version}":
        fail("typescript profile core version does not match the release tag")
    if profile.get("buildID") != f"{TYPESCRIPT_COLLECTOR}/{version}":
        fail("typescript profile build identity does not match the release tag")
    lock_sha = profile.get("lockSHA256")
    executable_sha = profile.get("executableSHA256")
    if not isinstance(lock_sha, str) or not HEX64_PATTERN.fullmatch(lock_sha):
        fail("typescript profile lock identity is invalid")
    if not isinstance(executable_sha, str) or not HEX64_PATTERN.fullmatch(executable_sha):
        fail("typescript profile executable identity is invalid")
    if executable_sha != hashlib.sha256(binary).hexdigest():
        fail("typescript collector binary does not match the profile executable identity")
    target_object = require_object(profile.get("target"), "typescript profile target")
    require_exact_keys(target_object, frozenset({"os", "arch"}), "typescript profile target")
    if target_object != {"os": os_name, "arch": arch}:
        fail("typescript profile target does not match the archive name")
    return lock_sha


def verify_build(
    build: dict[str, object],
    schema: str,
    keys: frozenset[str],
    target: str,
) -> tuple[str, str, bool, tuple[str, ...]]:
    require_exact_keys(build, keys, "typescript build provenance")
    if build.get("schema") != schema:
        fail("typescript build provenance schema is incompatible")
    source_sha = build.get("sourceSHA")
    if not isinstance(source_sha, str) or not SHA_PATTERN.fullmatch(source_sha):
        fail("typescript build provenance source SHA is invalid")
    manifest_sha = build.get("manifestSHA256")
    if not isinstance(manifest_sha, str) or not HEX64_PATTERN.fullmatch(manifest_sha):
        fail("typescript build provenance manifest digest is invalid")
    if build.get("rustToolchain") != RUST_TOOLCHAIN:
        fail("typescript build provenance Rust toolchain is incompatible")
    if build.get("targetTriple") != TYPESCRIPT_TARGETS[target][2]:
        fail("typescript build provenance target triple is incompatible")
    default_features = build.get("defaultFeatures")
    if default_features is not True:
        fail("typescript build provenance default-feature setting is incompatible")
    selected = build.get("selectedFeatures")
    if not isinstance(selected, list) or not all(
        isinstance(item, str) for item in cast(list[object], selected)
    ):
        fail("typescript selected features must be a JSON array of strings")
    return source_sha, manifest_sha, default_features, tuple(sorted(cast(list[str], selected)))


def verify_typescript_family(
    facts: list[TypeScriptArchiveFacts],
    expected_source_sha: str | None,
) -> None:
    if len(facts) != len(TYPESCRIPT_TARGETS) or {fact.target for fact in facts} != set(
        TYPESCRIPT_TARGETS
    ):
        fail("typescript family does not contain exactly the four expected targets")
    source_shas = {fact.source_sha for fact in facts}
    if len(source_shas) != 1:
        fail("typescript archives do not share one source SHA")
    if expected_source_sha is not None and source_shas != {expected_source_sha}:
        fail("typescript source SHA does not match the release source")
    if len({fact.manifest_sha for fact in facts}) != 1:
        fail("typescript archives do not share one Cargo manifest identity")
    if len({fact.lock_sha for fact in facts}) != 1:
        fail("typescript archives do not share one lock identity")
    if len({fact.toolchain for fact in facts}) != 1:
        fail("typescript archives do not share one Rust toolchain")
    if len({fact.default_features for fact in facts}) != 1:
        fail("typescript archives do not share one default-feature setting")
    if len({fact.selected_features for fact in facts}) != 1:
        fail("typescript archives do not share one selected-feature set")


def write_typescript_archive(archive: Path, members: list[tuple[str, bytes, int]]) -> None:
    seen: set[str] = set()
    with archive.open("wb") as output:
        with gzip.GzipFile(fileobj=output, mode="wb", compresslevel=9, mtime=0) as compressed:
            with tarfile.open(fileobj=compressed, mode="w", format=tarfile.PAX_FORMAT) as tar:
                for name, data, mode in members:
                    verify_member_name(name)
                    if name in seen:
                        fail(f"typescript archive member is duplicated: {name}")
                    seen.add(name)
                    info = tarfile.TarInfo(name)
                    info.size = len(data)
                    info.mode = mode
                    info.mtime = 0
                    tar.addfile(info, io.BytesIO(data))
    os.chmod(archive, 0o644)


def require_object(value: object, description: str) -> dict[str, object]:
    if not isinstance(value, dict):
        fail(f"{description} must be a JSON object")
    return {str(key): entry for key, entry in cast(dict[object, object], value).items()}

"""Release tag, SHA, repository, and source cohort contracts."""

from __future__ import annotations

import re
import tomllib
from pathlib import Path
from typing import cast

from verification_support import fail

TAG_PATTERN = re.compile(r"^v(?P<version>[0-9]+\.[0-9]+\.[0-9]+)$")
SHA_PATTERN = re.compile(r"^[0-9a-f]{40,64}$")
REPO_PATTERN = re.compile(r"^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")
COLLECTOR_PACKAGE = "valado-typescript-collector"
CARGO_MANIFEST = Path("collectors/typescript/Cargo.toml")
CARGO_LOCK = Path("collectors/typescript/Cargo.lock")


def release_version(tag: str) -> str:
    match = TAG_PATTERN.fullmatch(tag)
    if not match:
        fail(f"release tag is not a strict vX.Y.Z tag: {tag!r}")
    return match.group("version")


def validate_tag_sha(tag: str, sha: str) -> None:
    release_version(tag)
    if sha != sha.lower() or not SHA_PATTERN.fullmatch(sha):
        fail(f"release SHA is not a full lowercase Git object ID: {sha!r}")


def validate_repo(repo: str) -> str:
    if not REPO_PATTERN.fullmatch(repo):
        fail(f"repository must be owner/name, got {repo!r}")
    return repo


def load_toml(path: Path, description: str) -> dict[str, object]:
    try:
        with path.open("rb") as source:
            return tomllib.load(source)
    except tomllib.TOMLDecodeError as error:
        fail(f"{description} is not valid TOML: {error}")
    except OSError as error:
        fail(f"{description} is unavailable: {error}")


def require_table(value: object, description: str) -> dict[str, object]:
    if not isinstance(value, dict):
        fail(f"{description} must be a table")
    return cast(dict[str, object], value)


def require_table_list(value: object, description: str) -> list[object]:
    if not isinstance(value, list):
        fail(f"{description} must be an array")
    return cast(list[object], value)


def verify_manifest_package(manifest: dict[str, object], version: str, tag: str) -> None:
    package = require_table(manifest.get("package"), "collector manifest package")
    if package.get("name") != COLLECTOR_PACKAGE:
        fail(f"collector manifest is not the private package {COLLECTOR_PACKAGE}")
    if package.get("version") != version:
        fail(f"collector manifest version does not match release tag {tag}")
    if package.get("publish") is not False:
        fail("collector manifest is not publish = false")


def verify_lock_root(lock: dict[str, object], version: str, tag: str) -> None:
    packages = require_table_list(lock.get("package"), "collector lock package entries")
    matches: list[dict[str, object]] = []
    for entry in packages:
        if isinstance(entry, dict):
            table = cast(dict[str, object], entry)
            if table.get("name") == COLLECTOR_PACKAGE:
                matches.append(table)
    if not matches:
        fail("collector lock has no private package root")
    if len(matches) != 1:
        fail("collector lock has more than one private package root")
    locked = matches[0]
    if "source" in locked:
        fail("collector lock private package root resolves to a published source")
    if locked.get("version") != version:
        fail(f"collector lock version does not match release tag {tag}")


def verify_source_cohort(tag: str, root: Path = Path(".")) -> None:
    version = release_version(tag)
    verify_manifest_package(load_toml(root / CARGO_MANIFEST, "collector manifest"), version, tag)
    verify_lock_root(load_toml(root / CARGO_LOCK, "collector lock"), version, tag)

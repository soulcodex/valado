"""Validate the published build-v1 TypeScript collector supplier notice inventory."""

from __future__ import annotations

import re

from release_contract import require_table, require_table_list
from release_typescript_notices import RUST_TOOLCHAIN
from verification_support import fail, parse_json_object, require_exact_keys

TYPESCRIPT_NOTICE_SCHEMA = "valado-typescript-notices/v1"
SAFE_PATH_PATTERN = re.compile(r"^[A-Za-z0-9_.+-]+(?:/[A-Za-z0-9_.+-]+)*$")
SHA256_PATTERN = re.compile(r"^[0-9a-f]{64}$")


def parse_typescript_inventory(data: bytes) -> dict[str, str]:
    inventory = parse_json_object(data, "typescript notice inventory")
    require_exact_keys(
        inventory, frozenset({"schema", "rustLibrary", "packages"}), "typescript notice inventory"
    )
    if inventory.get("schema") != TYPESCRIPT_NOTICE_SCHEMA:
        fail("typescript notice inventory schema is incompatible")
    rust = require_table(inventory.get("rustLibrary"), "Rust library notice")
    if rust.get("version") != RUST_TOOLCHAIN:
        fail("Rust library notice version is incompatible")
    manifest_sha = rust.get("manifestSHA256")
    if not isinstance(manifest_sha, str) or not SHA256_PATTERN.fullmatch(manifest_sha):
        fail("Rust library notice manifest digest is invalid")
    digests = _text_digests(rust.get("texts"), "Rust library texts")
    for entry in require_table_list(inventory.get("packages"), "package notices"):
        package = require_table(entry, "package notice")
        for path, digest in _text_digests(package.get("texts"), "package texts").items():
            if path in digests:
                fail(f"typescript notice inventory has a duplicate text path: {path}")
            digests[path] = digest
    return digests


def _text_digests(value: object, description: str) -> dict[str, str]:
    digests: dict[str, str] = {}
    for entry in require_table_list(value, description):
        text = require_table(entry, description)
        path = text.get("path")
        digest = text.get("sha256")
        if not isinstance(path, str) or not isinstance(digest, str):
            fail(f"{description} entry is malformed")
        if not SHA256_PATTERN.fullmatch(digest):
            fail(f"{description} digest is invalid: {path!r}")
        if not SAFE_PATH_PATTERN.fullmatch(path) or ".." in path.split("/"):
            fail(f"{description} path is unsafe: {path!r}")
        digests[path] = digest
    return digests

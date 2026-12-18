"""Prepare TypeScript collector notice inputs and verify selected Rust docs."""

from __future__ import annotations

import tomllib
from pathlib import Path

from release_contract import require_table, require_table_list
from release_notices import require_regular_file
from verification_support import fail

RUST_TOOLCHAIN = "1.100.1"
RUST_MANIFEST_VERSION_PREFIX = "1.100.1 ("
RUST_LIBRARY_PREFIX = "third_party/licenses/rust"
TYPESCRIPT_NOTICE_PATH = "third_party/notices.md"
RUST_LIBRARY_TEXTS = (
    "COPYRIGHT-library.html",
    "licenses/Apache-2.0.txt",
    "licenses/BSD-2-Clause.txt",
    "licenses/CC-BY-SA-4.0.txt",
    "licenses/GCC-exception-3.1.txt",
    "licenses/GPL-2.0-only.txt",
    "licenses/GPL-3.0-or-later.txt",
    "licenses/ISC.txt",
    "licenses/LLVM-exception.txt",
    "licenses/MIT.txt",
    "licenses/NCSA.txt",
    "licenses/OFL-1.1.txt",
    "licenses/Unicode-3.0.txt",
)
RUST_LIBRARY_PATHS = tuple(
    f"{RUST_LIBRARY_PREFIX}/rust-{RUST_TOOLCHAIN}/{relative}" for relative in RUST_LIBRARY_TEXTS
)


def read_prepared_notices(path: Path) -> bytes:
    require_regular_file(path, "prepared notices")
    content = path.read_bytes()
    if not content:
        fail(f"prepared notices are empty: {path}")
    return content


def verify_rust_manifest(rust_manifest: Path, triple: str) -> None:
    require_regular_file(rust_manifest, "Rust channel manifest")
    try:
        with rust_manifest.open("rb") as source:
            manifest = tomllib.load(source)
    except (OSError, tomllib.TOMLDecodeError) as error:
        fail(f"Rust channel manifest is unavailable or invalid: {error}")
    rust = require_table(
        require_table(manifest.get("pkg"), "Rust manifest pkg").get("rust"),
        "Rust manifest rust",
    )
    version = rust.get("version")
    if not isinstance(version, str) or not version.startswith(RUST_MANIFEST_VERSION_PREFIX):
        fail("Rust channel manifest does not describe the pinned toolchain")
    target = require_table(
        require_table(rust.get("target"), "Rust manifest targets").get(triple),
        "Rust target",
    )
    components = [
        require_table(component, "Rust component").get("pkg")
        for component in require_table_list(target.get("components"), "Rust target components")
    ]
    if "rust-docs" not in components:
        fail(f"Rust target {triple} does not provide the rust-docs component")


def rust_library_texts(
    rust_docs: Path,
    rust_manifest: Path,
    triple: str,
) -> dict[str, bytes]:
    verify_rust_manifest(rust_manifest, triple)
    texts: dict[str, bytes] = {}
    for relative, archive_path in zip(RUST_LIBRARY_TEXTS, RUST_LIBRARY_PATHS, strict=True):
        source = rust_docs / relative
        require_regular_file(source, "Rust library text")
        content = source.read_bytes()
        if not content:
            fail(f"Rust library text is empty: {source}")
        texts[archive_path] = content
    return texts

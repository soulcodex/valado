"""Stage the closed TypeScript collector supplier text inventory from trusted inputs."""

from __future__ import annotations

import json
import re
import tomllib
from dataclasses import dataclass
from pathlib import Path

from release_contract import require_table, require_table_list
from release_notices import require_regular_file
from release_typescript_graph import reached_packages
from verification_support import fail, sha256_file

TYPESCRIPT_NOTICE_SCHEMA = "valado-typescript-notices/v1"
TYPESCRIPT_NOTICE_PATH = "third_party/notices.json"
RUST_LIBRARY_PREFIX = "third_party/licenses/rust"
RUST_TOOLCHAIN = "1.100.1"
RUST_MANIFEST_VERSION_PREFIX = "1.100.1 ("
TEXT_PREFIXES = ("license", "copying", "notice", "copyright", "patent", "unlicense")
SAFE_NAME_PATTERN = re.compile(r"^[A-Za-z0-9_.+-]+$")
RUST_LIBRARY_DIGESTS = {
    "COPYRIGHT-library.html": "626556344c12679d7cab2c1aa2ce80de01937b62c2c88c62f0650a469be18799",
    "licenses/Apache-2.0.txt": "074e6e32c86a4c0ef8b3ed25b721ca23aca83df277cd88106ef7177c354615ff",
    "licenses/BSD-2-Clause.txt": "f32fb3b417a194167cfad068223fc975ba96c5960513a10f66a3c28720aec1df",
    "licenses/CC-BY-SA-4.0.txt": "23ee78c8bae49cf08ea2f0c84945c66b987ebe4520881fb51b3dad4fb43d07c2",
    "licenses/GCC-exception-3.1.txt": (
        "a3966c9410ef94a1efbfa9ec04e9c1994026a70623fbf0885ce36737bfba3b54"
    ),
    "licenses/GPL-2.0-only.txt": (
        "54b212ba1f97f6948fa5486239ab505dd820b02e50cbfd296b4062c8609a70af"
    ),
    "licenses/GPL-3.0-or-later.txt": (
        "05315fce6c35f79b8a35454828995fa26336f235895ac64557abc028f4ffcea2"
    ),
    "licenses/ISC.txt": "0ff61769b238634e042ab759dddfd104a8e69d091e3600ae3410e401a6164381",
    "licenses/LLVM-exception.txt": (
        "e34c58338bd89d43e709e226610d8f32b3e3c47f4ad9a99a8dc1d4ac7842488e"
    ),
    "licenses/MIT.txt": "b85dcd3e453d05982552c52b5fc9e0bdd6d23c6f8e844b984a88af32570b0cc0",
    "licenses/NCSA.txt": "39cb0234065c92b9e6cee3830cbb52b1aa289aa8fe9ba2e66730fec5cf05c630",
    "licenses/OFL-1.1.txt": "8eea8287e5876b539670cadb82e99f9a7afddec6f6730811be1daf25d2e9bcfd",
    "licenses/Unicode-3.0.txt": "f5062c9a188d81dfe66b56db4182dcf9e4b17c0d9b0d311a8e20b3a1b075c443",
}
SUPPLIER_TEXTS = {
    "oxc-LICENSE": (
        "https://raw.githubusercontent.com/oxc-project/oxc/"
        "fb1f146b8c52beeda053eca28fc0cf0fb48b7c9d/LICENSE",
        "95ced5ecf1133fbf41d409b5555c86c344f83f3b019926057ddbc07cfdcc27b3",
    ),
    "oxc-resolver-LICENSE": (
        "https://raw.githubusercontent.com/oxc-project/oxc-resolver/"
        "f8a70f4fa90140a65fc8bd2aa11cea3a31a406f9/LICENSE",
        "95ced5ecf1133fbf41d409b5555c86c344f83f3b019926057ddbc07cfdcc27b3",
    ),
    "nodejs-built-in-modules-LICENSE": (
        "https://raw.githubusercontent.com/oxc-project/nodejs-built-in-modules/"
        "9117efa38fe088325e8a1036a8ddea7f3546c1ac/LICENSE",
        "20538257cfb1812d48164a7d11c0008a66b33c01b4debdfa0ec2a104fe00f028",
    ),
}


@dataclass(frozen=True, slots=True)
class SupplierText:
    name: str
    version: str
    license: str
    repository: str
    file: str


MISSING_TEXT_PACKAGES = tuple(
    SupplierText(name, "0.163.0", "MIT", "https://github.com/oxc-project/oxc", "oxc-LICENSE")
    for name in (
        "oxc_allocator",
        "oxc_ast",
        "oxc_ast_macros",
        "oxc_ast_visit",
        "oxc_data_structures",
        "oxc_diagnostics",
        "oxc_ecmascript",
        "oxc_estree",
        "oxc_parser",
        "oxc_regular_expression",
        "oxc_semantic",
        "oxc_span",
        "oxc_str",
        "oxc_syntax",
    )
) + (
    SupplierText(
        "oxc_resolver",
        "11.25.0",
        "MIT",
        "https://github.com/oxc-project/oxc-resolver",
        "oxc-resolver-LICENSE",
    ),
    SupplierText(
        "nodejs-built-in-modules",
        "1.0.0",
        "MIT",
        "https://github.com/oxc-project/nodejs-built-in-modules",
        "nodejs-built-in-modules-LICENSE",
    ),
)


def is_library_text(name: str) -> bool:
    return name.lower().startswith(TEXT_PREFIXES)


def package_text_files(directory: Path) -> list[Path]:
    if directory.is_symlink() or not directory.is_dir():
        fail(f"supplier package directory is missing or not a directory: {directory}")
    files: list[Path] = []
    for entry in sorted(directory.iterdir(), key=lambda item: item.name):
        if not is_library_text(entry.name):
            continue
        require_regular_file(entry, "supplier text")
        files.append(entry)
    return files


def supplier_for(package: dict[str, object]) -> SupplierText | None:
    for supplier in MISSING_TEXT_PACKAGES:
        if supplier.name == package.get("name") and supplier.version == package.get("version"):
            return supplier
    return None


def supplier_file(package: dict[str, object], supplier_root: Path) -> tuple[Path, str]:
    supplier = supplier_for(package)
    if supplier is None:
        fail(f"reached package has no supplied license text: {package.get('name')}")
    if (
        package.get("license") != supplier.license
        or package.get("repository") != supplier.repository
    ):
        fail(f"supplied license text identity does not match package: {supplier.name}")
    expected = SUPPLIER_TEXTS.get(supplier.file)
    if expected is None:
        fail(f"supplied license text is not reviewed: {supplier.file}")
    path = supplier_root / supplier.file
    require_regular_file(path, "supplied license text")
    if sha256_file(path) != expected[1]:
        fail(f"supplied license text digest does not match the reviewed pin: {supplier.file}")
    return path, expected[1]


def package_notice(
    package: dict[str, object],
    roles: set[str],
    features: list[str],
    supplier_root: Path,
) -> tuple[dict[str, object], dict[str, Path]]:
    name = package.get("name")
    version = package.get("version")
    if not isinstance(name, str) or not SAFE_NAME_PATTERN.fullmatch(name):
        fail(f"Cargo metadata package name is unsafe: {name!r}")
    if not isinstance(version, str) or not SAFE_NAME_PATTERN.fullmatch(version):
        fail(f"Cargo metadata package version is unsafe: {version!r}")
    directory = Path(str(package.get("manifest_path"))).parent
    sources = package_text_files(directory)
    files: dict[str, Path] = {}
    texts: list[dict[str, str]] = []
    if not sources:
        source, digest = supplier_file(package, supplier_root)
        archive_path = f"{RUST_LIBRARY_PREFIX}/{name}-{version}/{source.name}"
        texts.append({"path": archive_path, "sha256": digest})
        files[archive_path] = source
    else:
        for source in sources:
            archive_path = f"{RUST_LIBRARY_PREFIX}/{name}-{version}/{source.name}"
            texts.append({"path": archive_path, "sha256": sha256_file(source)})
            files[archive_path] = source
    notice: dict[str, object] = {
        "name": name,
        "version": version,
        "license": package.get("license"),
        "repository": package.get("repository"),
        "roles": sorted(roles),
        "features": features,
        "texts": texts,
    }
    return notice, files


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


def rust_library_notice(
    rust_docs: Path,
    rust_manifest: Path,
    triple: str,
) -> tuple[dict[str, object], dict[str, Path]]:
    verify_rust_manifest(rust_manifest, triple)
    texts: list[dict[str, str]] = []
    files: dict[str, Path] = {}
    for relative, digest in sorted(RUST_LIBRARY_DIGESTS.items()):
        source = rust_docs / relative
        require_regular_file(source, "Rust library text")
        if sha256_file(source) != digest:
            fail(f"Rust library text digest does not match the reviewed pin: {relative}")
        archive_path = f"{RUST_LIBRARY_PREFIX}/rust-{RUST_TOOLCHAIN}/{relative}"
        texts.append({"path": archive_path, "sha256": digest})
        files[archive_path] = source
    notice: dict[str, object] = {
        "version": RUST_TOOLCHAIN,
        "manifestSHA256": sha256_file(rust_manifest),
        "texts": texts,
    }
    return notice, files


def build_typescript_inventory(
    metadata: dict[str, object],
    supplier_root: Path,
    rust_docs: Path,
    rust_manifest: Path,
    triple: str,
) -> tuple[bytes, dict[str, Path]]:
    packages, roles, features = reached_packages(metadata)
    root = require_table(metadata.get("resolve"), "resolve").get("root")
    if not isinstance(root, str):
        fail("Cargo metadata resolve has no root package")
    notices: list[dict[str, object]] = []
    files: dict[str, Path] = {}
    for identifier in sorted(
        roles,
        key=lambda item: (
            str(packages[item].get("name")),
            str(packages[item].get("version")),
        ),
    ):
        if identifier == root:
            continue
        notice, package_files = package_notice(
            packages[identifier], roles[identifier], features[identifier], supplier_root
        )
        notices.append(notice)
        for archive_path, source in package_files.items():
            if archive_path in files:
                fail(f"supplier text archive path is duplicated: {archive_path}")
            files[archive_path] = source
    rust_library, rust_files = rust_library_notice(rust_docs, rust_manifest, triple)
    inventory: dict[str, object] = {
        "schema": TYPESCRIPT_NOTICE_SCHEMA,
        "rustLibrary": rust_library,
        "packages": notices,
    }
    data = (json.dumps(inventory, indent=2, sort_keys=True) + "\n").encode()
    files.update(rust_files)
    return data, files

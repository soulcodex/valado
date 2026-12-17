"""Typed command inputs for the TypeScript collector release packager."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
from typing import Final

from release_typescript_archive import TYPESCRIPT_TARGETS

PACKAGE_COMMAND: Final = "package"
MANIFEST_COMMAND: Final = "manifest"


@dataclass(frozen=True, slots=True)
class PackageArguments:
    tag: str
    sha: str
    target: str
    source: Path
    binary: Path
    metadata: Path
    rust_docs: Path
    rust_manifest: Path
    supplier_texts: Path
    output: Path


@dataclass(frozen=True, slots=True)
class ManifestArguments:
    archives: Path
    source: Path
    tag: str
    sha: str
    output: Path


type TypeScriptCommand = PackageArguments | ManifestArguments


def build_parser(description: str | None) -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=description)
    subparsers = parser.add_subparsers(dest="command", required=True)
    package = subparsers.add_parser(PACKAGE_COMMAND, help="package one built collector target")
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
    manifest = subparsers.add_parser(
        MANIFEST_COMMAND, help="assemble four built collector archives"
    )
    manifest.add_argument("--archives", type=Path, required=True)
    manifest.add_argument("--source", type=Path, required=True)
    manifest.add_argument("--tag", required=True)
    manifest.add_argument("--sha", required=True)
    manifest.add_argument("--output", type=Path, required=True)
    return parser


def parse_arguments(argv: list[str] | None, description: str | None) -> TypeScriptCommand:
    arguments = build_parser(description).parse_args(argv)
    if arguments.command == PACKAGE_COMMAND:
        return PackageArguments(
            tag=arguments.tag,
            sha=arguments.sha,
            target=arguments.target,
            source=arguments.source,
            binary=arguments.binary,
            metadata=arguments.metadata,
            rust_docs=arguments.rust_docs,
            rust_manifest=arguments.rust_manifest,
            supplier_texts=arguments.supplier_texts,
            output=arguments.output,
        )
    return ManifestArguments(
        archives=arguments.archives,
        source=arguments.source,
        tag=arguments.tag,
        sha=arguments.sha,
        output=arguments.output,
    )

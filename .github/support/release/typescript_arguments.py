"""Typed command inputs for the TypeScript collector release packager."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path

from release_typescript_archive import TYPESCRIPT_TARGETS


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


def package_arguments(values: dict[str, object]) -> PackageArguments:
    match values:
        case {
            "tag": str(tag),
            "sha": str(sha),
            "target": str(target),
            "source": Path() as source,
            "binary": Path() as binary,
            "metadata": Path() as metadata,
            "rust_docs": Path() as rust_docs,
            "rust_manifest": Path() as rust_manifest,
            "supplier_texts": Path() as supplier_texts,
            "output": Path() as output,
        }:
            return PackageArguments(
                tag=tag,
                sha=sha,
                target=target,
                source=source,
                binary=binary,
                metadata=metadata,
                rust_docs=rust_docs,
                rust_manifest=rust_manifest,
                supplier_texts=supplier_texts,
                output=output,
            )
    raise TypeError("package parser produced invalid arguments")


def manifest_arguments(values: dict[str, object]) -> ManifestArguments:
    match values:
        case {
            "archives": Path() as archives,
            "source": Path() as source,
            "tag": str(tag),
            "sha": str(sha),
            "output": Path() as output,
        }:
            return ManifestArguments(archives, source, tag, sha, output)
    raise TypeError("manifest parser produced invalid arguments")


def parse_arguments(argv: list[str] | None, description: str | None) -> TypeScriptCommand:
    values: dict[str, object] = vars(build_parser(description).parse_args(argv))
    if values["command"] == "package":
        return package_arguments(values)
    return manifest_arguments(values)

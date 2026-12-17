"""Behavior tests for TypeScript collector package assembly from trusted inputs."""

from __future__ import annotations

import hashlib
import json
import shutil
import subprocess
import tarfile
import unittest
from dataclasses import dataclass
from pathlib import Path

from release_typescript_archive import ROOT_MEMBERS, TYPESCRIPT_NOTICE_PATH, typescript_archive_name
from release_typescript_notices import RUST_LIBRARY_DIGESTS
from test_release_fixtures import SHA, TAG, TARGETS
from test_release_support import file_digest, temporary_root
from test_release_typescript_support import DEP_TEXT, VERSION, run_manifest, run_packager


@dataclass(frozen=True, slots=True)
class PackageFixture:
    source: Path
    binary: Path
    metadata: Path
    supplier: Path
    dependency: Path


class TypeScriptPackageTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = temporary_root(self)

    def require_rust_docs(self) -> tuple[Path, Path]:
        rustc = shutil.which("rustc")
        if rustc is None:
            raise unittest.SkipTest("pinned Rust toolchain is required for packaging tests")
        result = subprocess.run(  # noqa: S603 - pinned host Rust toolchain lookup
            [rustc, "--print", "sysroot"], check=False, capture_output=True, text=True
        )
        if result.returncode != 0:
            raise unittest.SkipTest("pinned Rust toolchain is required for packaging tests")
        sysroot = Path(result.stdout.strip())
        docs = sysroot / "share" / "doc" / "rust"
        manifest = sysroot / "lib" / "rustlib" / "multirust-channel-manifest.toml"
        for relative, digest in RUST_LIBRARY_DIGESTS.items():
            path = docs / relative
            if not path.is_file() or file_digest(path) != digest:
                raise unittest.SkipTest("pinned rust-docs component is not installed")
        return docs, manifest

    def fixture(self) -> PackageFixture:
        source = self.root / "source"
        collector = source / "collectors" / "typescript"
        collector.mkdir(parents=True)
        (collector / "Cargo.toml").write_text(
            '[package]\nname = "valado-typescript-collector"\nversion = "0.1.0"\n'
            'edition = "2024"\npublish = false\n',
            encoding="utf-8",
        )
        (collector / "Cargo.lock").write_text(
            'version = 4\n\n[[package]]\nname = "valado-typescript-collector"\n'
            'version = "0.1.0"\n\n[[package]]\nname = "dep"\nversion = "1.0.0"\n',
            encoding="utf-8",
        )
        for name in ROOT_MEMBERS:
            (source / name).write_text(f"{name} text\n", encoding="utf-8")
        dependency = self.root / "dep"
        dependency.mkdir()
        (dependency / "Cargo.toml").write_text('[package]\nname = "dep"\n', encoding="utf-8")
        (dependency / "LICENSE").write_bytes(DEP_TEXT)
        packages = [
            {
                "id": "root",
                "name": "valado-typescript-collector",
                "version": "0.1.0",
                "manifest_path": str(collector / "Cargo.toml"),
                "targets": [{"kind": ["lib"]}],
            },
            {
                "id": "dep",
                "name": "dep",
                "version": "1.0.0",
                "manifest_path": str(dependency / "Cargo.toml"),
                "license": "MIT",
                "repository": "https://example.test/dep",
                "targets": [{"kind": ["lib"]}],
            },
        ]
        dep_kinds: list[dict[str, str | None]] = [{"kind": None}]
        root_features: list[str] = []
        dep_dependencies: list[dict[str, object]] = []
        metadata = {
            "packages": packages,
            "resolve": {
                "root": "root",
                "nodes": [
                    {
                        "id": "root",
                        "deps": [{"pkg": "dep", "dep_kinds": dep_kinds}],
                        "features": root_features,
                    },
                    {"id": "dep", "deps": dep_dependencies, "features": ["default"]},
                ],
            },
        }
        metadata_path = self.root / "metadata.json"
        metadata_path.write_text(json.dumps(metadata), encoding="utf-8")
        binary = self.root / "collector"
        binary.write_bytes(b"built collector")
        supplier = self.root / "supplier"
        supplier.mkdir()
        return PackageFixture(
            source=source,
            binary=binary,
            metadata=metadata_path,
            supplier=supplier,
            dependency=dependency,
        )

    def package(
        self, fixture: PackageFixture, target: str, output: Path
    ) -> subprocess.CompletedProcess[str]:
        docs, manifest = self.require_rust_docs()
        return run_packager(
            [
                "package",
                "--tag",
                TAG,
                "--sha",
                SHA,
                "--target",
                target,
                "--source",
                str(fixture.source),
                "--binary",
                str(fixture.binary),
                "--metadata",
                str(fixture.metadata),
                "--rust-docs",
                str(docs),
                "--rust-manifest",
                str(manifest),
                "--supplier-texts",
                str(fixture.supplier),
                "--output",
                str(output),
            ]
        )

    def test_package_builds_verified_family(self) -> None:
        fixture = self.fixture()
        archives = self.root / "archives"
        archives.mkdir()
        for target in TARGETS:
            output = self.root / f"out-{target}"
            result = self.package(fixture, target, output)
            self.assertEqual(result.returncode, 0, result.stderr)
            name = typescript_archive_name(VERSION, target)
            (archives / name).write_bytes((output / name).read_bytes())
        result = run_manifest(archives, fixture.source, self.root / "family")
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_package_includes_all_supplied_license_variants(self) -> None:
        fixture = self.fixture()
        dependency = fixture.dependency
        variants = {
            "LICENSE": b"license\n",
            "LICENSE-APACHE": b"apache\n",
            "LICENSE-MIT": b"mit\n",
            "COPYING": b"copying\n",
            "COPYING.LESSER": b"lesser\n",
            "UNLICENSE": b"unlicense\n",
            "NOTICE": b"notice\n",
            "COPYRIGHT": b"copyright\n",
            "PATENTS": b"patents\n",
        }
        for name, data in variants.items():
            (dependency / name).write_bytes(data)
        output = self.root / "out"
        result = self.package(fixture, TARGETS[0], output)
        self.assertEqual(result.returncode, 0, result.stderr)
        archive = output / typescript_archive_name(VERSION, TARGETS[0])
        with tarfile.open(archive) as source:
            for name, data in variants.items():
                member = f"third_party/licenses/rust/dep-1.0.0/{name}"
                extracted = source.extractfile(member)
                if extracted is None:
                    self.fail(member)
                with extracted:
                    self.assertEqual(extracted.read(), data, member)
            inventory_source = source.extractfile(TYPESCRIPT_NOTICE_PATH)
            if inventory_source is None:
                self.fail(TYPESCRIPT_NOTICE_PATH)
            with inventory_source:
                inventory = json.loads(inventory_source.read())
        package = next(item for item in inventory["packages"] if item["name"] == "dep")
        listed = {text["path"]: text["sha256"] for text in package["texts"]}
        for name, data in variants.items():
            path = f"third_party/licenses/rust/dep-1.0.0/{name}"
            self.assertEqual(listed[path], hashlib.sha256(data).hexdigest(), path)

    def test_package_rejects_missing_supplied_text(self) -> None:
        fixture = self.fixture()
        (fixture.dependency / "LICENSE").unlink()
        result = self.package(fixture, TARGETS[0], self.root / "out")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("no supplied license text", result.stderr)

    def test_package_refuses_existing_output(self) -> None:
        fixture = self.fixture()
        output = self.root / "out"
        output.mkdir()
        result = self.package(fixture, TARGETS[0], output)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("already exists", result.stderr)

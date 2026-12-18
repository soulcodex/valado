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

from release_typescript_archive import (
    BUILD_MEMBER,
    ROOT_MEMBERS,
    TYPESCRIPT_BUILD_SCHEMA_V2,
    TYPESCRIPT_LEGACY_NOTICE_PATH,
    typescript_archive_name,
)
from release_typescript_notices import (
    RUST_LIBRARY_PATHS,
    RUST_LIBRARY_TEXTS,
    TYPESCRIPT_NOTICE_PATH,
)
from test_release_fixtures import SHA, TAG, TARGETS
from test_release_support import temporary_root
from test_release_typescript_support import NOTICES_MD, VERSION, run_manifest, run_packager


@dataclass(frozen=True, slots=True)
class PackageFixture:
    source: Path
    binary: Path
    notices: Path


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
        if not docs.is_dir() or not manifest.is_file():
            raise unittest.SkipTest("pinned rust-docs component is not installed")
        for relative in RUST_LIBRARY_TEXTS:
            path = docs / relative
            if path.is_symlink() or not path.is_file():
                raise unittest.SkipTest("pinned rust-docs component is not installed")
        return docs, manifest

    def fixture(self, name: str = "fixture") -> PackageFixture:
        base = self.root / name
        source = base / "source"
        collector = source / "collectors" / "typescript"
        collector.mkdir(parents=True)
        (collector / "Cargo.toml").write_text(
            '[package]\nname = "valado-typescript-collector"\nversion = "0.1.0"\n'
            'edition = "2024"\npublish = false\n',
            encoding="utf-8",
        )
        (collector / "Cargo.lock").write_text(
            'version = 4\n\n[[package]]\nname = "valado-typescript-collector"\nversion = "0.1.0"\n',
            encoding="utf-8",
        )
        for root_member in ROOT_MEMBERS:
            (source / root_member).write_text(f"{root_member} text\n", encoding="utf-8")
        binary = base / "collector"
        binary.write_bytes(b"built collector")
        notices = base / "notices.md"
        notices.write_bytes(NOTICES_MD)
        return PackageFixture(source=source, binary=binary, notices=notices)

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
                "--rust-docs",
                str(docs),
                "--rust-manifest",
                str(manifest),
                "--notices",
                str(fixture.notices),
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

    def test_package_bundles_generated_notices_and_rust_library(self) -> None:
        fixture = self.fixture()
        output = self.root / "out"
        result = self.package(fixture, TARGETS[0], output)
        self.assertEqual(result.returncode, 0, result.stderr)
        archive = output / typescript_archive_name(VERSION, TARGETS[0])
        with tarfile.open(archive) as source:
            names = set(source.getnames())
            self.assertIn(TYPESCRIPT_NOTICE_PATH, names)
            self.assertNotIn(TYPESCRIPT_LEGACY_NOTICE_PATH, names)
            self.assertTrue(set(RUST_LIBRARY_PATHS) <= names)
            extracted = source.extractfile(TYPESCRIPT_NOTICE_PATH)
            if extracted is None:
                self.fail(TYPESCRIPT_NOTICE_PATH)
            with extracted:
                self.assertEqual(extracted.read(), fixture.notices.read_bytes())
            build_source = source.extractfile(BUILD_MEMBER)
            if build_source is None:
                self.fail(BUILD_MEMBER)
            with build_source:
                build = json.loads(build_source.read())
        self.assertEqual(build["schema"], TYPESCRIPT_BUILD_SCHEMA_V2)
        self.assertEqual(
            build["noticeSHA256"], hashlib.sha256(fixture.notices.read_bytes()).hexdigest()
        )

    def test_package_rejects_invalid_prepared_notices(self) -> None:
        for case in ("missing", "empty", "symlink"):
            with self.subTest(case=case):
                fixture = self.fixture(case)
                if case == "missing":
                    fixture.notices.unlink()
                elif case == "empty":
                    fixture.notices.write_bytes(b"")
                else:
                    target = fixture.notices.parent / "selected-notices"
                    target.write_bytes(NOTICES_MD)
                    fixture.notices.unlink()
                    fixture.notices.symlink_to(target)
                output = self.root / f"invalid-out-{case}"
                result = self.package(fixture, TARGETS[0], output)
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("notices", result.stderr)
                self.assertFalse(output.exists())

    def test_package_refuses_existing_output(self) -> None:
        fixture = self.fixture()
        output = self.root / "out"
        output.mkdir()
        result = self.package(fixture, TARGETS[0], output)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("already exists", result.stderr)

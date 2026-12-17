"""Behavior tests for exact TypeScript collector archive manifest preparation."""

from __future__ import annotations

import unittest
from pathlib import Path

from release_typescript_archive import typescript_archive_name
from test_release_fixtures import TARGETS
from test_release_support import file_digest, temporary_root
from test_release_typescript_support import VERSION, RecipeHashes, run_manifest, write_family


class TypeScriptManifestTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = temporary_root(self)

    def make_source(self) -> Path:
        source = self.root / "source"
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
        return source

    def make_family(self, source: Path) -> Path:
        collector = source / "collectors" / "typescript"
        return write_family(
            self.root / "inputs",
            with_manifest=False,
            hashes=RecipeHashes(
                manifest=file_digest(collector / "Cargo.toml"),
                lock=file_digest(collector / "Cargo.lock"),
            ),
        )

    def test_manifest_copies_exact_archives_without_rebuilding(self) -> None:
        source = self.make_source()
        archives = self.make_family(source)
        before = {path.name: path.read_bytes() for path in archives.iterdir()}
        output = self.root / "output"
        result = run_manifest(archives, source, output)
        self.assertEqual(result.returncode, 0, result.stderr)
        expected = set(before) | {"TYPESCRIPT_SHA256SUMS"}
        self.assertEqual({path.name for path in output.iterdir()}, expected)
        for name, data in before.items():
            self.assertEqual((output / name).read_bytes(), data)

    def test_manifest_rejects_missing_archive(self) -> None:
        source = self.make_source()
        archives = self.make_family(source)
        (archives / typescript_archive_name(VERSION, TARGETS[0])).unlink()
        result = run_manifest(archives, source, self.root / "output")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly the four expected archives", result.stderr)

    def test_manifest_rejects_recipe_mismatch(self) -> None:
        source = self.make_source()
        archives = write_family(self.root / "inputs", with_manifest=False)
        result = run_manifest(archives, source, self.root / "output")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("recipe does not match", result.stderr)

    def test_manifest_refuses_existing_output(self) -> None:
        source = self.make_source()
        archives = self.make_family(source)
        output = self.root / "output"
        output.mkdir()
        result = run_manifest(archives, source, output)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("already exists", result.stderr)

#!/usr/bin/env python3
"""Behavior tests for the release source cohort gate."""

from __future__ import annotations

import os
import subprocess
import sys
import unittest
from pathlib import Path

from test_release_support import temporary_root

VERIFY = Path(__file__).with_name("verify.py")
SHA = "a" * 40
TAG = "v0.4.2"
COLLECTOR = "valado-typescript-collector"
REGISTRY = "registry+https://github.com/rust-lang/crates.io-index"


class CohortTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = temporary_root(self)
        self.collector = self.root / "collectors" / "typescript"
        self.collector.mkdir(parents=True)

    def write_manifest(
        self, *, version: str = "0.4.2", publish: str = "false", name: str = COLLECTOR
    ) -> None:
        content = (
            f'[package]\nname = "{name}"\nversion = "{version}"\n'
            f'edition = "2024"\npublish = {publish}\n'
        )
        (self.collector / "Cargo.toml").write_text(content, encoding="utf-8")

    def write_lock(
        self, *, version: str = "0.4.2", name: str = COLLECTOR, source: str | None = None
    ) -> None:
        entry = f'name = "{name}"\nversion = "{version}"\n'
        if source is not None:
            entry += f'source = "{source}"\n'
        content = (
            'version = 4\n\n[[package]]\nname = "support"\nversion = "1.2.3"\n'
            f'source = "{REGISTRY}"\n\n[[package]]\n{entry}'
        )
        (self.collector / "Cargo.lock").write_text(content, encoding="utf-8")

    def write_duplicate_lock(self) -> None:
        content = (
            'version = 4\n\n[[package]]\nname = "support"\nversion = "1.2.3"\n\n'
            f'[[package]]\nname = "{COLLECTOR}"\nversion = "0.4.2"\n\n'
            f'[[package]]\nname = "{COLLECTOR}"\nversion = "0.4.2"\n'
        )
        (self.collector / "Cargo.lock").write_text(content, encoding="utf-8")

    def run_cohort(self, *, tag: str = TAG) -> subprocess.CompletedProcess[str]:
        return subprocess.run(  # noqa: S603 - current interpreter runs repo verifier
            [
                sys.executable,
                str(VERIFY),
                "cohort",
                "--tag",
                tag,
                "--sha",
                SHA,
                "--root",
                str(self.root),
            ],
            cwd=self.root,
            env=dict(os.environ),
            check=False,
            capture_output=True,
            text=True,
        )

    def assert_rejected(self, result: subprocess.CompletedProcess[str], message: str) -> None:
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(result.stdout, "")
        self.assertIn(message, result.stderr)

    def test_matching_private_cohort_passes(self) -> None:
        self.write_manifest()
        self.write_lock()
        result = self.run_cohort()
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "")
        self.assertEqual(result.stderr, "")

    def test_matching_bumped_cohort_passes(self) -> None:
        self.write_manifest(version="0.5.0")
        self.write_lock(version="0.5.0")
        result = self.run_cohort(tag="v0.5.0")
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_tag_manifest_mismatch_rejected(self) -> None:
        self.write_manifest(version="0.4.1")
        self.write_lock(version="0.4.1")
        result = self.run_cohort()
        self.assert_rejected(result, "manifest version does not match release tag")

    def test_manifest_lock_mismatch_rejected(self) -> None:
        self.write_manifest(version="0.4.2")
        self.write_lock(version="0.4.1")
        result = self.run_cohort()
        self.assert_rejected(result, "lock version does not match release tag")

    def test_missing_private_lock_root_rejected(self) -> None:
        self.write_manifest()
        self.write_lock(name="another-package")
        result = self.run_cohort()
        self.assert_rejected(result, "no private package root")

    def test_duplicate_private_lock_root_rejected(self) -> None:
        self.write_manifest()
        self.write_duplicate_lock()
        result = self.run_cohort()
        self.assert_rejected(result, "more than one private package root")

    def test_publish_drift_rejected(self) -> None:
        self.write_manifest(publish="true")
        self.write_lock()
        result = self.run_cohort()
        self.assert_rejected(result, "not publish = false")

    def test_published_lock_source_rejected(self) -> None:
        self.write_manifest()
        self.write_lock(source=REGISTRY)
        result = self.run_cohort()
        self.assert_rejected(result, "published source")

    def test_wrong_manifest_package_rejected(self) -> None:
        self.write_manifest(name="another-package")
        self.write_lock()
        result = self.run_cohort()
        self.assert_rejected(result, "private package")

    def test_invalid_manifest_toml_rejected(self) -> None:
        self.write_manifest()
        (self.collector / "Cargo.lock").write_text("version = [", encoding="utf-8")
        result = self.run_cohort()
        self.assert_rejected(result, "not valid TOML")

    def test_missing_manifest_rejected(self) -> None:
        self.write_lock()
        result = self.run_cohort()
        self.assert_rejected(result, "collector manifest is unavailable")

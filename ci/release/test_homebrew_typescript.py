"""Behavior tests for TypeScript collector Homebrew formula updates."""

from __future__ import annotations

import contextlib
import io
import unittest
from dataclasses import dataclass
from pathlib import Path

import homebrew_tap
from release_typescript_archive import typescript_archive_name
from test_release_support import temporary_root
from test_release_typescript_support import (
    refresh_manifest,
    rewrite_members,
    typescript_members,
    write_family,
)

TYPESCRIPT_FORMULA_PATH = Path("Formula/valado-typescript.rb")
CORE_FORMULA_PATH = Path("Formula/valado.rb")
TAG = "v0.1.0"
VERSION = "0.1.0"


@dataclass(frozen=True)
class RunResult:
    returncode: int
    stdout: str
    stderr: str


def typescript_family(root: Path, *, version: str = VERSION) -> Path:
    family = write_family(root / f"typescript-{version}", version=version)
    (family / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"verified-signature-placeholder")
    return family


def manifest_digests(family: Path) -> dict[str, str]:
    digests: dict[str, str] = {}
    manifest = (family / "TYPESCRIPT_SHA256SUMS").read_text(encoding="utf-8")
    for line in manifest.splitlines():
        digest, name = line.split("  ")
        digests[name] = digest
    return digests


class HomebrewTypeScriptTapTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = temporary_root(self)
        self.tap = self.root / "tap"
        self.tap.mkdir()
        self.formula = self.tap / TYPESCRIPT_FORMULA_PATH

    def run_updater(
        self,
        family: Path,
        *,
        formula: str = "valado-typescript",
        tag: str = TAG,
        tap_root: Path | None = None,
    ) -> RunResult:
        target_tap = self.tap if tap_root is None else tap_root
        stdout = io.StringIO()
        stderr = io.StringIO()
        with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
            return_code = homebrew_tap.main(
                [
                    "--formula",
                    formula,
                    "--bundle",
                    str(family),
                    "--tag",
                    tag,
                    "--tap-root",
                    str(target_tap),
                ]
            )
        return RunResult(return_code, stdout.getvalue(), stderr.getvalue())

    def assert_failed_without_write(self, result: RunResult, message: str) -> None:
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(message, result.stderr)
        self.assertFalse(self.formula.exists())

    def test_typescript_create_renders_private_companion(self) -> None:
        family = typescript_family(self.root)
        result = self.run_updater(family)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "created Formula/valado-typescript.rb 0.1.0\n")
        content = self.formula.read_text(encoding="utf-8")
        self.assertIn("class ValadoTypescript < Formula", content)
        self.assertIn('depends_on "soulcodex/tap/valado"', content)
        self.assertIn('libexec.install Dir["*"]', content)
        self.assertNotIn("bin.install", content)
        self.assertNotIn("cargo", content.lower())
        self.assertNotIn('depends_on "rust"', content)
        self.assertIn('dep("valado").opt_bin/"valado"', content)
        self.assertIn("--adapter typescript", content)
        digests = manifest_digests(family)
        for target in ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64"):
            name = f"valado-typescript_0.1.0_{target}.tar.gz"
            self.assertIn(f"releases/download/v0.1.0/{name}", content)
            self.assertIn(f'sha256 "{digests[name]}"', content)
        self.assertEqual(self.formula.stat().st_mode & 0o777, 0o644)

    def test_typescript_update_preserves_core_formula(self) -> None:
        core_formula = self.tap / CORE_FORMULA_PATH
        core_formula.parent.mkdir()
        core_formula.write_text("# core formula sentinel\n", encoding="utf-8")
        before = core_formula.read_bytes()
        self.assertEqual(self.run_updater(typescript_family(self.root)).returncode, 0)
        result = self.run_updater(typescript_family(self.root, version="0.2.0"), tag="v0.2.0")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "updated Formula/valado-typescript.rb 0.2.0\n")
        content = self.formula.read_text(encoding="utf-8")
        self.assertIn("valado-typescript_0.2.0_darwin_arm64.tar.gz", content)
        self.assertNotIn("valado-typescript_0.1.0_", content)
        self.assertEqual(core_formula.read_bytes(), before)

    def test_typescript_identical_rerun_is_unchanged(self) -> None:
        family = typescript_family(self.root)
        self.assertEqual(self.run_updater(family).returncode, 0)
        before = self.formula.read_bytes()
        before_inode = self.formula.stat().st_ino
        result = self.run_updater(family)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "unchanged Formula/valado-typescript.rb 0.1.0\n")
        self.assertEqual(self.formula.read_bytes(), before)
        self.assertEqual(self.formula.stat().st_ino, before_inode)

    def test_typescript_conflict_does_not_replace_formula(self) -> None:
        family = typescript_family(self.root)
        self.assertEqual(self.run_updater(family).returncode, 0)
        self.formula.write_text(self.formula.read_text(encoding="utf-8") + "# conflict\n")
        before = self.formula.read_bytes()
        result = self.run_updater(family)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("already has version 0.1.0 with different content", result.stderr)
        self.assertEqual(self.formula.read_bytes(), before)

    def test_typescript_downgrade_does_not_replace_formula(self) -> None:
        self.assertEqual(
            self.run_updater(
                typescript_family(self.root, version="0.2.0"), tag="v0.2.0"
            ).returncode,
            0,
        )
        before = self.formula.read_bytes()
        result = self.run_updater(typescript_family(self.root))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("tap formula version 0.2.0 is newer than release 0.1.0", result.stderr)
        self.assertEqual(self.formula.read_bytes(), before)

    def test_typescript_invalid_families_fail_without_write(self) -> None:
        cases = {
            "missing": ("six expected files", self.remove_archive),
            "extra": ("six expected files", self.add_extra_file),
            "duplicate": ("duplicate archive", self.duplicate_manifest),
            "tampered": ("typescript archive digest does not match", self.tamper_archive),
            "mismatched": ("target does not match", self.mismatch_target),
        }
        for name, (message, mutate) in cases.items():
            with self.subTest(name=name):
                self.formula.unlink(missing_ok=True)
                family = typescript_family(self.root / name)
                mutate(family)
                result = self.run_updater(family)
                self.assert_failed_without_write(result, message)

    def remove_archive(self, family: Path) -> None:
        (family / typescript_archive_name(VERSION, "linux_arm64")).unlink()

    def add_extra_file(self, family: Path) -> None:
        (family / "extra.txt").write_text("unexpected\n", encoding="utf-8")

    def duplicate_manifest(self, family: Path) -> None:
        manifest = family / "TYPESCRIPT_SHA256SUMS"
        lines = manifest.read_text(encoding="utf-8").splitlines()
        lines[1] = lines[0]
        manifest.write_text("\n".join(lines) + "\n", encoding="utf-8")

    def tamper_archive(self, family: Path) -> None:
        archive = family / typescript_archive_name(VERSION, "darwin_amd64")
        archive.write_bytes(archive.read_bytes() + b"tampered")

    def mismatch_target(self, family: Path) -> None:
        archive = family / typescript_archive_name(VERSION, "darwin_amd64")
        rewrite_members(archive, typescript_members("linux_arm64"))
        refresh_manifest(family)

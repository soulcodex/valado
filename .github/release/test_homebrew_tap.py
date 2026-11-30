"""Behavior tests for deterministic Homebrew tap formula updates."""

from __future__ import annotations

import contextlib
import hashlib
import io
import tempfile
import unittest
from dataclasses import dataclass
from pathlib import Path

import homebrew_tap

FORMULA_PATH = Path("Formula/valado.rb")
TARGETS = ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64")
TAG = "v0.1.0"
VERSION = "0.1.0"


def digest(content: bytes) -> str:
    return hashlib.sha256(content).hexdigest()


@dataclass(frozen=True)
class RunResult:
    returncode: int
    stdout: str
    stderr: str


class HomebrewTapTests(unittest.TestCase):
    def setUp(self) -> None:
        self.temporary = tempfile.TemporaryDirectory()
        self.root = Path(self.temporary.name)
        self.tap = self.root / "tap"
        self.tap.mkdir()
        self.formula = self.tap / FORMULA_PATH
        self.digests: dict[str, str] = {}

    def tearDown(self) -> None:
        self.temporary.cleanup()

    def make_bundle(self, *, version: str = VERSION) -> Path:
        bundle = self.root / f"bundle-{version}"
        bundle.mkdir()
        lines: list[str] = []
        self.digests = {}
        for target in TARGETS:
            name = f"valado_{version}_{target}.tar.gz"
            content = f"archive:{version}:{target}".encode()
            (bundle / name).write_bytes(content)
            self.digests[name] = digest(content)
            lines.append(f"{self.digests[name]}  {name}")
        (bundle / "SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="utf-8")
        (bundle / "SHA256SUMS.sig").write_bytes(b"verified-signature-placeholder")
        return bundle

    def run_updater(
        self, bundle: Path, *, tag: str = TAG, tap_root: Path | None = None
    ) -> RunResult:
        target_tap = self.tap if tap_root is None else tap_root
        stdout = io.StringIO()
        stderr = io.StringIO()
        with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
            return_code = homebrew_tap.main(
                [
                    "--bundle",
                    str(bundle),
                    "--tag",
                    tag,
                    "--tap-root",
                    str(target_tap),
                ]
            )
        return RunResult(return_code, stdout.getvalue(), stderr.getvalue())

    def manifest_lines(self, bundle: Path) -> list[str]:
        return (bundle / "SHA256SUMS").read_text(encoding="utf-8").splitlines()

    def write_manifest(self, bundle: Path, lines: list[str]) -> None:
        (bundle / "SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="utf-8")

    def assert_failed_without_write(self, result: RunResult, message: str) -> None:
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(message, result.stderr)
        self.assertFalse(self.formula.exists())

    def test_create_installs_four_platform_assets_and_notices(self) -> None:
        bundle = self.make_bundle()
        result = self.run_updater(bundle)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "created Formula/valado.rb 0.1.0\n")
        content = self.formula.read_text(encoding="utf-8")
        self.assertIn('bin.install "valado"', content)
        self.assertIn('doc.install "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md"', content)
        self.assertIn('(pkgshare/"third_party").install "third_party/licenses"', content)
        for target in TARGETS:
            name = f"valado_0.1.0_{target}.tar.gz"
            self.assertIn(f"releases/download/v0.1.0/{name}", content)
            self.assertIn(f'sha256 "{self.digests[name]}"', content)
        self.assertIn('repository = testpath/"repository"', content)
        self.assertIn('system bin/"valado", "init", repository', content)
        self.assertIn('assert_predicate repository/"valado.yaml", :file?', content)
        self.assertIn('shell_output("#{bin}/valado config check #{repository}")', content)
        self.assertEqual(self.formula.stat().st_mode & 0o777, 0o644)

    def test_update_replaces_previous_version(self) -> None:
        self.assertEqual(self.run_updater(self.make_bundle()).returncode, 0)
        bundle = self.make_bundle(version="0.2.0")
        result = self.run_updater(bundle, tag="v0.2.0")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "updated Formula/valado.rb 0.2.0\n")
        content = self.formula.read_text(encoding="utf-8")
        self.assertIn("releases/download/v0.2.0/valado_0.2.0_darwin_arm64.tar.gz", content)
        self.assertIn(f'sha256 "{self.digests["valado_0.2.0_linux_amd64.tar.gz"]}"', content)
        self.assertNotIn("valado_0.1.0_", content)

    def test_identical_rerun_is_unchanged(self) -> None:
        bundle = self.make_bundle()
        self.assertEqual(self.run_updater(bundle).returncode, 0)
        before = self.formula.read_bytes()
        before_inode = self.formula.stat().st_ino
        result = self.run_updater(bundle)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "unchanged Formula/valado.rb 0.1.0\n")
        self.assertEqual(self.formula.read_bytes(), before)
        self.assertEqual(self.formula.stat().st_ino, before_inode)

    def test_same_version_with_different_content_fails_closed(self) -> None:
        bundle = self.make_bundle()
        self.assertEqual(self.run_updater(bundle).returncode, 0)
        self.formula.write_text(self.formula.read_text(encoding="utf-8") + "# conflict\n")
        before = self.formula.read_bytes()
        result = self.run_updater(bundle)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("already has version 0.1.0 with different content", result.stderr)
        self.assertEqual(self.formula.read_bytes(), before)

    def test_older_release_does_not_replace_newer_formula(self) -> None:
        self.assertEqual(
            self.run_updater(self.make_bundle(version="0.2.0"), tag="v0.2.0").returncode,
            0,
        )
        before = self.formula.read_bytes()
        result = self.run_updater(self.make_bundle())
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("tap formula version 0.2.0 is newer than release 0.1.0", result.stderr)
        self.assertEqual(self.formula.read_bytes(), before)

    def test_same_input_renders_identical_bytes(self) -> None:
        bundle = self.make_bundle()
        first = self.root / "first-tap"
        second = self.root / "second-tap"
        self.assertEqual(self.run_updater(bundle, tap_root=first).returncode, 0)
        self.assertEqual(self.run_updater(bundle, tap_root=second).returncode, 0)
        self.assertEqual((first / FORMULA_PATH).read_bytes(), (second / FORMULA_PATH).read_bytes())

    def test_noncanonical_tag_is_rejected(self) -> None:
        bundle = self.make_bundle()
        for tag in ("0.1.0", "v1.2", "v1.2.3-rc.1", "v01.2.3", "v1.2.3+build"):
            with self.subTest(tag=tag):
                result = self.run_updater(bundle, tag=tag)
                self.assert_failed_without_write(result, "strict canonical vX.Y.Z tag")

    def test_missing_manifest_entry_is_rejected(self) -> None:
        bundle = self.make_bundle()
        self.write_manifest(bundle, self.manifest_lines(bundle)[:-1])
        self.assert_failed_without_write(self.run_updater(bundle), "exactly four entries")

    def test_duplicate_manifest_entry_is_rejected(self) -> None:
        bundle = self.make_bundle()
        lines = self.manifest_lines(bundle)
        lines[1] = lines[0]
        self.write_manifest(bundle, lines)
        self.assert_failed_without_write(self.run_updater(bundle), "duplicate archive")

    def test_unexpected_manifest_asset_is_rejected(self) -> None:
        bundle = self.make_bundle()
        lines = self.manifest_lines(bundle)
        checksum, _, _ = lines[0].partition("  ")
        lines[0] = f"{checksum}  valado_0.1.0_windows_amd64.tar.gz"
        self.write_manifest(bundle, lines)
        self.assert_failed_without_write(self.run_updater(bundle), "unexpected archive")

    def test_missing_bundle_archive_is_rejected(self) -> None:
        bundle = self.make_bundle()
        (bundle / "valado_0.1.0_linux_arm64.tar.gz").unlink()
        self.assert_failed_without_write(self.run_updater(bundle), "six expected files")

    def test_invalid_manifest_digest_is_rejected(self) -> None:
        bundle = self.make_bundle()
        lines = self.manifest_lines(bundle)
        _, _, name = lines[0].partition("  ")
        lines[0] = f"{'A' * 64}  {name}"
        self.write_manifest(bundle, lines)
        self.assert_failed_without_write(self.run_updater(bundle), "unexpected line")

    def test_tampered_archive_is_rejected(self) -> None:
        bundle = self.make_bundle()
        archive = bundle / "valado_0.1.0_darwin_amd64.tar.gz"
        archive.write_bytes(archive.read_bytes() + b"tampered")
        self.assert_failed_without_write(self.run_updater(bundle), "does not match")

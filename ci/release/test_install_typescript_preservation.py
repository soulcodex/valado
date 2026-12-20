"""Behavior tests for existing collector family preservation and containment."""

from __future__ import annotations

from pathlib import Path

from test_install_key_support import require_real_gpg
from test_installer_typescript_support import (
    FAKE_MV,
    TypeScriptInstallerSupport,
    typescript_archive_name,
)


class TypeScriptPreservationInstallTests(TypeScriptInstallerSupport):
    def write_previous_family(self) -> Path:
        family = self.family_dir()
        family.mkdir(parents=True)
        sentinel = family / "previous-sentinel"
        sentinel.write_text("previous family\n", encoding="utf-8")
        return sentinel

    def enable_fake_mv(self) -> None:
        self.write_executable(self.fake_bin / "mv", FAKE_MV)

    def test_existing_family_requires_force_and_replaces_on_success(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        family = self.family_dir()
        family.mkdir(parents=True)
        sentinel = family / "previous-sentinel"
        sentinel.write_text("previous family\n", encoding="utf-8")

        result = self.run_install("--adapter", "typescript")
        self.assert_failed(result, "already exists")
        self.assertEqual(sentinel.read_text(encoding="utf-8"), "previous family\n")
        self.assert_no_curl()
        self.assert_not_installed()

        result = self.run_install("--adapter", "typescript", "--force")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertFalse(sentinel.exists())
        self.assertTrue((family / "bin" / "valado-typescript-collector").is_file())
        self.assertEqual(list(self.family_parent().glob(".valado-typescript.*")), [])

    def test_foreign_selection_types_are_refused(self) -> None:
        version = self.default_version
        self.make_typescript_release(version)
        target = self.root / "foreign-target"
        target.mkdir()
        sentinel = target / "sentinel"
        sentinel.write_text("foreign target\n", encoding="utf-8")
        family = self.family_dir()
        family.parent.mkdir(parents=True)
        family.symlink_to(target, target_is_directory=True)

        result = self.run_install("--adapter", "typescript", "--force")
        self.assert_failed(result, "not an ordinary directory")
        self.assertTrue(family.is_symlink())
        self.assertEqual(sentinel.read_text(encoding="utf-8"), "foreign target\n")
        self.assert_no_curl()
        self.assert_not_installed()

        family.unlink()
        family.write_text("foreign file\n", encoding="utf-8")
        binary = self.root / "fixture-bin"
        binary.mkdir()
        result = self.run_install(
            "--adapter",
            "typescript",
            "--bin-dir",
            str(binary),
            "--force",
        )
        self.assert_failed(result, "not an ordinary directory")
        self.assertEqual(family.read_text(encoding="utf-8"), "foreign file\n")
        self.assert_no_curl()
        self.assert_not_installed(binary)

    def test_relative_xdg_data_home_is_refused_before_download(self) -> None:
        self.make_typescript_release(self.default_version)
        result = self.run_install("--adapter", "typescript", XDG_DATA_HOME="relative/data")
        self.assert_failed(result, "XDG_DATA_HOME must be an absolute path")
        self.assert_no_curl()
        self.assert_not_installed()

    def test_homebrew_cellar_destination_is_refused(self) -> None:
        version = self.default_version
        self.make_typescript_release(version)
        cellar_bin = self.root / "homebrew" / "Cellar" / "valado" / "1.2.3" / "bin"
        cellar_bin.mkdir(parents=True)
        link = self.root / "cellar-link"
        link.symlink_to(cellar_bin, target_is_directory=True)

        for name, bin_dir in (("direct", cellar_bin), ("symlink", link)):
            with self.subTest(case=name):
                result = self.run_install(
                    "--adapter",
                    "typescript",
                    "--bin-dir",
                    str(bin_dir),
                )
                self.assert_failed(result, "Homebrew Cellar")
                self.assertEqual(list(cellar_bin.iterdir()), [])
                self.assert_no_curl()
        self.assertFalse(self.family_dir().exists())

    def test_typescript_failure_after_core_install_preserves_previous_family(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        family = self.family_dir()
        family.mkdir(parents=True)
        sentinel = family / "previous-sentinel"
        sentinel.write_text("previous family\n", encoding="utf-8")
        selected = typescript_archive_name(version, "darwin_arm64")
        (self.fixtures / selected).write_bytes(b"corrupt typescript archive")

        result = self.run_install("--adapter", "typescript", "--force")
        self.assert_failed(result, "TypeScript collector was not prepared")
        self.assertIn("valado core remains installed", result.stderr)
        payload = sentinel.read_text(encoding="utf-8")
        self.assertEqual(payload, "previous family\n")
        self.assertFalse((family / "bin" / "valado-typescript-collector").exists())
        self.assertEqual(list(self.family_parent().glob(".valado-typescript.*")), [])
        self.assertEqual(
            self.destination().read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )

    def test_failed_candidate_rename_restores_previous_family(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        sentinel = self.write_previous_family()
        self.enable_fake_mv()
        result = self.run_install(
            "--adapter",
            "typescript",
            "--force",
            FAKE_MV_MODE="reject-activation",
        )
        self.assert_failed(result, "TypeScript collector was not prepared")
        self.assertIn("valado core remains installed", result.stderr)
        self.assertIn("TypeScript staging path", result.stderr)
        self.assertEqual(sentinel.read_text(encoding="utf-8"), "previous family\n")
        family = self.family_dir()
        self.assertFalse((family / "bin" / "valado-typescript-collector").exists())
        self.assertEqual(list(family.parent.glob(".valado-typescript.*")), [])
        self.assertEqual(
            self.destination().read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )

    def test_handled_termination_after_aside_restores_previous_family(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        sentinel = self.write_previous_family()
        self.enable_fake_mv()
        result = self.run_install(
            "--adapter",
            "typescript",
            "--force",
            FAKE_MV_MODE="signal-after-aside",
        )
        self.assert_failed(result, "TypeScript collector was not prepared")
        self.assertIn("valado core remains installed", result.stderr)
        self.assertIn("TypeScript staging path", result.stderr)
        self.assertNotIn("retained the previous TypeScript collector", result.stderr)
        self.assertEqual(sentinel.read_text(encoding="utf-8"), "previous family\n")
        family = self.family_dir()
        self.assertFalse((family / "bin" / "valado-typescript-collector").exists())
        self.assertEqual(list(family.parent.glob(".valado-typescript.*")), [])
        self.assertEqual(
            self.destination().read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )

    def test_failed_restore_retains_previous_family(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        self.write_previous_family()
        self.enable_fake_mv()
        result = self.run_install(
            "--adapter",
            "typescript",
            "--force",
            FAKE_MV_MODE="fail-restore",
        )
        self.assert_failed(result, "valado core remains installed")
        self.assertIn("retained the previous TypeScript collector", result.stderr)
        family = self.family_dir()
        self.assertFalse(family.exists())
        retained = list(family.parent.glob(".valado-typescript.*/previous/previous-sentinel"))
        self.assertEqual(len(retained), 1, result.stderr)
        self.assertEqual(retained[0].read_text(encoding="utf-8"), "previous family\n")
        self.assertIn(str(retained[0].parent), result.stderr)
        self.assertEqual(
            list(family.parent.glob(".valado-typescript.*/previous/previous")),
            [],
        )

    def test_install_leaves_previous_profile_family_untouched(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        previous = self.family_parent() / "oxc-static-v2"
        previous.mkdir(parents=True)
        sentinel = previous / "previous-profile-sentinel"
        sentinel.write_text("previous profile family\n", encoding="utf-8")

        result = self.run_install("--adapter", "typescript")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue(self.family_dir().is_dir())
        self.assertEqual(sentinel.read_text(encoding="utf-8"), "previous profile family\n")
        self.assertEqual(sorted(path.name for path in previous.iterdir()), [sentinel.name])
        self.assertEqual(list(self.family_parent().glob(".valado-typescript.*")), [])

    def test_missing_cellar_suffix_with_parent_components_is_refused(self) -> None:
        cellar = self.root / "brew" / "Cellar"
        cellar.mkdir(parents=True)
        bin_dir = cellar / "missing" / ".." / "valado" / "1.2.3" / "bin"
        result = self.run_install(
            "--adapter",
            "typescript",
            "--bin-dir",
            str(bin_dir),
        )
        self.assert_failed(result, "dot components")
        self.assert_no_curl()
        self.assertFalse((cellar / "valado").exists())
        self.assertFalse((cellar / "missing").exists())
        self.assertFalse(self.family_dir().exists())

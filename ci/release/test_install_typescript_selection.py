"""Behavior tests for installer adapter selection and core-only independence."""

from __future__ import annotations

import shutil

from test_installer_support import BASE_TOOLS
from test_installer_typescript_support import TypeScriptInstallerSupport


class TypeScriptSelectionInstallTests(TypeScriptInstallerSupport):
    def test_help_documents_adapter_and_typescript_requirements(self) -> None:
        result = self.run_install("--help")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("--adapter ADAPTER", result.stdout)
        self.assertIn("typescript", result.stdout)
        self.assertIn("TYPESCRIPT_SHA256SUMS", result.stdout)
        self.assertIn("valado/tools/typescript/oxc-static", result.stdout)
        self.assertIn("gpg is", result.stdout)
        self.assertIn("prepared, not executed", result.stdout)
        self.assert_no_curl()

    def test_invalid_adapter_selection_has_no_effects(self) -> None:
        xdg = self.root / "xdg-data"
        cases = (
            ("missing", ("--adapter",)),
            ("empty", ("--adapter", "")),
            ("equals-empty", ("--adapter=",)),
            ("unknown", ("--adapter", "rust")),
            ("equals-unknown", ("--adapter=typescripts",)),
        )
        for name, arguments in cases:
            with self.subTest(case=name):
                result = self.run_install(*arguments, XDG_DATA_HOME=str(xdg))
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertIn("adapter", result.stderr)
                self.assert_no_curl()
                self.assert_not_installed()
                self.assertFalse(xdg.exists())

    def test_typescript_requires_gpg_before_download_or_write(self) -> None:
        self.make_typescript_release(self.default_version)
        digest_tool = next(
            tool for tool in ("sha256sum", "shasum", "openssl") if shutil.which(tool)
        )
        environment = self.restricted_environment(
            "no-gpg-typescript",
            (*BASE_TOOLS, digest_tool),
        )
        xdg = self.root / "no-gpg-xdg"
        environment["XDG_DATA_HOME"] = str(xdg)
        result = self.run_install(
            "--adapter",
            "typescript",
            environment=environment,
        )
        self.assert_failed(result, "gpg is required")
        self.assert_no_curl()
        self.assert_not_installed()
        self.assertFalse(xdg.exists())

    def test_go_adapter_installs_core_only(self) -> None:
        version = self.default_version
        self.make_typescript_release(version)
        cases = (
            ("default", (), ""),
            ("explicit", ("--adapter", "go"), str(self.root / "relative-ignored")),
            ("equals", ("--adapter=go",), "relative-ignored"),
        )
        for index, (name, arguments, xdg) in enumerate(cases):
            with self.subTest(case=name):
                self.reset_curl_log()
                bin_dir = self.root / f"go-bin-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                    *arguments,
                    XDG_DATA_HOME=xdg,
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertEqual(
                    self.destination(bin_dir).read_bytes(),
                    f"binary:{version}:darwin_arm64\n".encode(),
                )
                self.assertNotIn("TYPESCRIPT", "\n".join(self.curl_lines()))
                self.assertFalse(self.family_dir().exists())
                self.assertNotIn("TypeScript collector", result.stdout)
                self.assert_clean(bin_dir)

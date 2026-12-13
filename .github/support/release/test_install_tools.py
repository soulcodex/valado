"""Environment and tool discovery tests for the native installer."""

from __future__ import annotations

import shutil

from test_installer_support import BASE_TOOLS, InstallerTestSupport


class InstallToolTests(InstallerTestSupport):
    def test_missing_required_tools(self) -> None:
        version = self.default_version
        self.make_release(version)
        cases = (
            ("no-awk", tuple(tool for tool in BASE_TOOLS if tool != "awk"), True),
            ("no-curl", BASE_TOOLS, False),
            ("no-mktemp", tuple(tool for tool in BASE_TOOLS if tool != "mktemp"), True),
            ("no-tar", tuple(tool for tool in BASE_TOOLS if tool != "tar"), True),
        )
        for index, (name, tools, include_curl) in enumerate(cases):
            with self.subTest(case=name):
                environment = self.restricted_environment(
                    f"{name}-{index}",
                    tools,
                    include_curl=include_curl,
                )
                bin_dir = self.root / f"tools-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                    environment=environment,
                )
                self.assert_failed(result)
                self.assert_not_installed(bin_dir)

    def test_sha256_tool_fallbacks_and_absence(self) -> None:
        version = self.default_version
        self.make_release(version)
        available = tuple(tool for tool in ("sha256sum", "shasum", "openssl") if shutil.which(tool))
        self.assertTrue(available)
        for index, tool in enumerate(available):
            with self.subTest(tool=tool):
                environment = self.restricted_environment(
                    f"digest-{index}",
                    (*BASE_TOOLS, tool),
                )
                bin_dir = self.root / f"digest-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                    environment=environment,
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertTrue(self.destination(bin_dir).exists())

        environment = self.restricted_environment("no-digest", BASE_TOOLS)
        result = self.run_install(
            "--version",
            version,
            environment=environment,
        )
        self.assert_failed(result, "no SHA-256 tool found")

    def test_strict_signature_requires_gpg_before_download(self) -> None:
        version = self.default_version
        self.make_release(version)
        digest_tool = next(
            tool for tool in ("sha256sum", "shasum", "openssl") if shutil.which(tool)
        )
        environment = self.restricted_environment(
            "no-gpg",
            (*BASE_TOOLS, digest_tool),
        )
        result = self.run_install(
            "--version",
            version,
            "--strict-signature",
            environment=environment,
        )
        self.assert_failed(result, "gpg is required")
        self.assert_no_curl()

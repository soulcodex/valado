"""Behavior tests for native installer help and platform selection."""

from __future__ import annotations

import stat

from test_installer_support import InstallerTestSupport


class InstallPlatformTests(InstallerTestSupport):
    def test_help_documents_trust_root_and_options(self) -> None:
        result = self.run_install("--help")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("--strict-signature", result.stdout)
        self.assertIn("--bin-dir", result.stdout)
        self.assertIn(self.default_version, result.stdout)
        self.assertIn("trust root", result.stdout)
        self.assertIn("do not authenticate", result.stdout)
        self.assert_no_curl()

    def test_default_install_verifies_checksum_only(self) -> None:
        self.make_release(self.default_version)
        result = self.run_install()
        self.assertEqual(result.returncode, 0, result.stderr)

        destination = self.destination()
        self.assertEqual(
            destination.read_bytes(),
            f"binary:{self.default_version}:darwin_arm64\n".encode(),
        )
        self.assertTrue(destination.stat().st_mode & stat.S_IXUSR)
        self.assertEqual(
            self.curl_lines(),
            [
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/SHA256SUMS",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/"
                f"{self.archive_name(self.default_version, 'darwin_arm64')}",
            ],
        )
        self.assertNotIn("public.asc", "\n".join(self.curl_lines()))
        self.assertNotIn("SHA256SUMS.sig", "\n".join(self.curl_lines()))
        self.assertIn("checksum verified", result.stdout)
        self.assertNotIn("signature verified", result.stdout)
        self.assert_clean()

    def test_explicit_version_and_custom_bin_dir(self) -> None:
        version = "v9.8.7"
        self.make_release(version)
        bin_dir = self.root / "custom" / "bin"
        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            self.destination(bin_dir).read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )
        self.assertIn(
            f"https://github.com/soulcodex/valado/releases/download/{version}/"
            f"{self.archive_name(version, 'darwin_arm64')}",
            self.curl_lines(),
        )
        self.assert_clean(bin_dir)

    def test_platform_mapping(self) -> None:
        version = self.default_version
        self.make_release(version)
        cases = (
            ("Darwin", "x86_64", "darwin_amd64"),
            ("Darwin", "arm64", "darwin_arm64"),
            ("Linux", "amd64", "linux_amd64"),
            ("Linux", "aarch64", "linux_arm64"),
        )
        for index, (system, machine, target) in enumerate(cases):
            with self.subTest(system=system, machine=machine):
                bin_dir = self.root / f"mapping-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                    FAKE_UNAME_S=system,
                    FAKE_UNAME_M=machine,
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertEqual(
                    self.destination(bin_dir).read_bytes(),
                    f"binary:{version}:{target}\n".encode(),
                )

    def test_unknown_platform_fails_before_download(self) -> None:
        for system, machine in (("FreeBSD", "amd64"), ("Linux", "riscv64")):
            with self.subTest(system=system, machine=machine):
                result = self.run_install(
                    FAKE_UNAME_S=system,
                    FAKE_UNAME_M=machine,
                )
                self.assert_failed(result, "unsupported")
                self.assert_no_curl()
                self.assert_not_installed()

    def test_invalid_versions_fail_before_download(self) -> None:
        versions = (
            "0.1.0",
            "v0.1",
            "v0.1.0.0",
            "v0.1.0-rc1",
            "v0.1.0 ",
            "v1.2.3/../../evil",
            "v1..2",
            "",
        )
        for version in versions:
            with self.subTest(version=version):
                result = self.run_install("--version", version)
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertIn("version must be a vX.Y.Z", result.stderr)
                self.assert_no_curl()
                self.assert_not_installed()

    def test_invalid_invocations_use_usage_status(self) -> None:
        cases = (
            ("--version",),
            ("--bin-dir",),
            ("--unknown",),
            ("unexpected",),
        )
        for arguments in cases:
            with self.subTest(arguments=arguments):
                result = self.run_install(*arguments)
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assert_no_curl()

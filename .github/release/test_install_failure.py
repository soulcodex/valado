"""Behavior tests for native installer checksum, archive, and failure handling."""

from __future__ import annotations

import os
import shutil
import unittest

from test_installer_support import BASE_TOOLS, InstallerTestSupport, TarEntry, make_archive


class InstallTests(InstallerTestSupport):
    def test_checksum_mismatch_fails_and_preserves_existing(self) -> None:
        version = self.default_version
        self.make_release(version)
        lines = self.manifest_lines(version)
        lines[1] = f"{'0' * 64}  {self.archive_name(version, 'darwin_arm64')}"
        self.write_manifest_lines(lines)
        bin_dir = self.root / "existing"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")

        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
            "--force",
        )
        self.assert_failed(result, "checksum mismatch")
        self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")
        self.assert_clean(bin_dir)

    def test_manifest_shape_failures(self) -> None:
        version = self.default_version
        self.make_release(version)
        base_lines = self.manifest_lines(version)

        cases: dict[str, list[str]] = {
            "missing-selected": [
                base_lines[0],
                base_lines[0],
                base_lines[2],
                base_lines[3],
            ],
            "duplicate-selected": [
                base_lines[0],
                base_lines[1],
                base_lines[1],
                base_lines[3],
            ],
            "extra-entry": [*base_lines, base_lines[0]],
            "short-digest": [
                f"{'a' * 63}  {self.archive_name(version, 'darwin_amd64')}",
                *base_lines[1:],
            ],
            "uppercase-digest": [
                f"{base_lines[0][:64].upper()}  "
                f"{self.archive_name(version, 'darwin_amd64')}",
                *base_lines[1:],
            ],
            "single-space": [base_lines[0].replace("  ", " "), *base_lines[1:]],
            "three-spaces": [base_lines[0].replace("  ", "   "), *base_lines[1:]],
            "unexpected-name": [
                base_lines[0].replace(
                    self.archive_name(version, "darwin_amd64"), "evil.tar.gz"
                ),
                *base_lines[1:],
            ],
            "three-lines": base_lines[:3],
            "no-lines": [],
        }

        for index, (name, lines) in enumerate(cases.items()):
            with self.subTest(case=name):
                self.reset_curl_log()
                self.write_manifest_lines(lines)
                bin_dir = self.root / f"manifest-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                )
                self.assert_failed(result, "checksum manifest")
                self.assert_not_installed(bin_dir)
                self.assert_clean(bin_dir)

    def test_manifest_nul_byte_fails(self) -> None:
        version = self.default_version
        self.make_release(version)
        content = (self.fixtures / "SHA256SUMS").read_bytes().replace(b"  ", b"\x00\x00", 1)
        (self.fixtures / "SHA256SUMS").write_bytes(content)
        result = self.run_install("--version", version)
        self.assert_failed(result, "NUL")
        self.assert_not_installed()

    def test_missing_manifest_and_archive_fail(self) -> None:
        version = self.default_version
        self.make_release(version)
        (self.fixtures / "SHA256SUMS").unlink()
        result = self.run_install("--version", version)
        self.assert_failed(result, "download failed")
        self.assert_not_installed()

        self.reset_curl_log()
        self.make_release(version)
        (self.fixtures / self.archive_name(version, "darwin_arm64")).unlink()
        result = self.run_install("--version", version)
        self.assert_failed(result, "download failed")
        self.assert_not_installed()

    def test_archive_extraction_failures(self) -> None:
        version = self.default_version
        self.make_release(version)
        valid = (self.fixtures / self.archive_name(version, "darwin_arm64")).read_bytes()
        cases = {
            "corrupt": b"not a tar archive",
            "truncated": valid[: len(valid) // 2],
            "symlink": make_archive(
                [TarEntry("valado", kind="symlink", linkname="/etc/passwd")]
            ),
            "hardlink": make_archive(
                [
                    TarEntry("target", data=b"target"),
                    TarEntry("valado", kind="hardlink", linkname="target"),
                ]
            ),
            "directory": make_archive([TarEntry("valado", kind="directory")]),
            "duplicate": make_archive(
                [
                    TarEntry("valado", data=b"one"),
                    TarEntry("valado", data=b"two"),
                ]
            ),
            "missing-member": make_archive([TarEntry("LICENSE", data=b"license")]),
        }
        for index, (name, content) in enumerate(cases.items()):
            with self.subTest(case=name):
                self.set_selected_archive(version, "darwin_arm64", content)
                bin_dir = self.root / f"archive-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                )
                self.assert_failed(result)
                self.assert_not_installed(bin_dir)
                self.assert_clean(bin_dir)

    def test_archive_extra_entries_are_not_extracted(self) -> None:
        version = self.default_version
        self.make_release(version)
        escaped = self.root / "escaped"
        content = make_archive(
            [
                TarEntry("valado", data=b"safe binary\n"),
                TarEntry(str(escaped), data=b"evil"),
                TarEntry("../relative-escape", data=b"evil"),
            ]
        )
        self.set_selected_archive(version, "darwin_arm64", content)
        result = self.run_install("--version", version)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertFalse(escaped.exists())
        self.assertEqual(self.destination().read_bytes(), b"safe binary\n")
        self.assert_clean()

    def test_existing_destination_requires_force(self) -> None:
        version = self.default_version
        self.make_release(version)
        bin_dir = self.root / "collision"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")

        result = self.run_install("--version", version, "--bin-dir", str(bin_dir))
        self.assert_failed(result, "use --force")
        self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")

        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
            "--force",
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            destination.read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )
        self.assert_clean(bin_dir)

    def test_force_does_not_replace_a_destination_directory(self) -> None:
        version = self.default_version
        self.make_release(version)
        bin_dir = self.root / "directory-collision"
        bin_dir.mkdir()
        target = self.root / "directory-target"
        target.mkdir()
        destination = self.destination(bin_dir)
        destination.symlink_to(target, target_is_directory=True)

        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
            "--force",
        )
        self.assert_failed(result, "destination is a directory")
        self.assertTrue(destination.is_symlink())
        self.assertEqual(list(target.iterdir()), [])
        self.assert_clean(bin_dir)

    def test_failed_force_replacement_preserves_existing(self) -> None:
        version = self.default_version
        self.make_release(version)
        self.set_selected_archive(version, "darwin_arm64", b"corrupt archive")
        bin_dir = self.root / "preserve"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")

        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
            "--force",
        )
        self.assert_failed(result)
        self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")
        self.assert_clean(bin_dir)

    def test_unwritable_bin_directory_fails(self) -> None:
        if hasattr(os, "geteuid") and os.geteuid() == 0:
            raise unittest.SkipTest("root bypasses directory permissions")
        version = self.default_version
        self.make_release(version)
        bin_dir = self.root / "readonly"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")
        bin_dir.chmod(0o555)
        try:
            result = self.run_install(
                "--version",
                version,
                "--bin-dir",
                str(bin_dir),
                "--force",
            )
            self.assert_failed(result)
            self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")
            self.assertEqual(list(bin_dir.glob(".valado-install.*")), [])
        finally:
            bin_dir.chmod(0o755)
        self.assert_clean(bin_dir)

    def test_install_does_not_execute_the_binary(self) -> None:
        version = self.default_version
        self.make_release(version)
        marker = self.home / "executed"
        content = f'#!/bin/sh\nprintf executed > "{marker}"\n'.encode()
        self.set_selected_archive(
            version,
            "darwin_arm64",
            make_archive([TarEntry("valado", data=content)]),
        )
        result = self.run_install("--version", version)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertFalse(marker.exists())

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
        available = tuple(
            tool for tool in ("sha256sum", "shasum", "openssl") if shutil.which(tool)
        )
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
            tool
            for tool in ("sha256sum", "shasum", "openssl")
            if shutil.which(tool)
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

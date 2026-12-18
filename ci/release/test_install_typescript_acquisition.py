"""Behavior tests for TypeScript collector acquisition, trust and partial state."""

from __future__ import annotations

import shutil
import stat
from pathlib import Path

from test_install_key_support import require_real_gpg
from test_installer_support import BASE_TOOLS, TarEntry
from test_installer_typescript_support import (
    TypeScriptInstallerSupport,
    replace_entry,
    typescript_archive_name,
    typescript_binary,
    typescript_entries,
    typescript_profile,
)

SYSTEM_TEMP_DIR = Path("/tmp")  # noqa: S108 - snapshots the installer's short private GPG home


class TypeScriptAcquisitionInstallTests(TypeScriptInstallerSupport):
    def test_typescript_prepares_matching_core_and_collector(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        tmp_gpg_homes = set(SYSTEM_TEMP_DIR.glob("valado-gpg.*"))
        result = self.run_install("--adapter", "typescript")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(set(SYSTEM_TEMP_DIR.glob("valado-gpg.*")), tmp_gpg_homes)

        self.assertEqual(
            self.destination().read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )
        family = self.family_dir()
        binary = family / "bin" / "valado-typescript-collector"
        self.assertEqual(binary.read_bytes(), typescript_binary(version, "darwin_arm64"))
        self.assertTrue(binary.stat().st_mode & stat.S_IXUSR)
        self.assertEqual(
            (family / "profile.json").read_bytes(),
            typescript_profile(version, "darwin_arm64"),
        )
        self.assertEqual(
            sorted(str(path.relative_to(family)) for path in family.rglob("*")),
            ["bin", "bin/valado-typescript-collector", "profile.json"],
        )
        self.assertEqual(list(self.family_parent().glob(".valado-typescript.*")), [])
        self.assertEqual(
            self.verified_signatures(),
            ["SHA256SUMS.sig", "TYPESCRIPT_SHA256SUMS.sig"],
        )
        self.assertEqual(
            self.curl_lines(),
            [
                f"https://github.com/soulcodex/valado/releases/download/{version}/SHA256SUMS",
                f"https://raw.githubusercontent.com/soulcodex/valado/{version}/release/public.asc",
                f"https://github.com/soulcodex/valado/releases/download/{version}/SHA256SUMS.sig",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{version}/valado_{version.removeprefix('v')}_darwin_arm64.tar.gz",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{version}/TYPESCRIPT_SHA256SUMS",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{version}/TYPESCRIPT_SHA256SUMS.sig",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{version}/valado-typescript_{version.removeprefix('v')}_darwin_arm64.tar.gz",
            ],
        )
        self.assertIn("Prepared the TypeScript collector at", result.stdout)
        self.assertIn("both families", result.stdout)
        self.assert_clean()

    def test_typescript_installs_only_runtime_members_with_safe_archive_extras(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        base = typescript_entries(version, "darwin_arm64")
        extras = [
            TarEntry("archive-notes.txt", data=b"safe archive data\n"),
            TarEntry("build.json", data=b'{"schema":"unrelated"}\n'),
            TarEntry("LICENSE", data=b"archive license text\n"),
            TarEntry("NOTICE", data=b"archive notice text\n"),
            TarEntry("THIRD_PARTY_NOTICES.md", data=b"archive supplementary text\n"),
            TarEntry("third_party/notices.md", data=b"# archive notice content\n"),
            TarEntry("third_party/notices.json", data=b'{"packages":[]}\n'),
            TarEntry("third_party/archive-data/notes.txt", data=b"nested archive data\n"),
            TarEntry("profile.json.backup", data=b"prefix collision\n"),
            TarEntry("bin/valado-typescript-collector.backup", data=b"prefix collision\n"),
        ]
        self.set_typescript_archive(version, "darwin_arm64", [*base, *extras])
        result = self.run_install("--adapter", "typescript")
        self.assertEqual(result.returncode, 0, result.stderr)
        family = self.family_dir()
        self.assertEqual(
            sorted(str(path.relative_to(family)) for path in family.rglob("*")),
            ["bin", "bin/valado-typescript-collector", "profile.json"],
        )
        self.assertEqual(
            (family / "bin" / "valado-typescript-collector").read_bytes(),
            typescript_binary(version, "darwin_arm64"),
        )
        self.assertEqual(
            (family / "profile.json").read_bytes(),
            typescript_profile(version, "darwin_arm64"),
        )
        self.assertEqual(list(self.family_parent().glob(".valado-typescript.*")), [])
        self.assert_clean()

    def test_long_owned_tmpdir_still_prepares_with_short_private_gpg_home(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        long_tmp = self.root.joinpath(*["long-owned-tmpdir"] * 6)
        long_tmp.mkdir(parents=True)
        self.assertGreater(len(str(long_tmp)), 104)
        existing_gpg_homes = set(SYSTEM_TEMP_DIR.glob("valado-gpg.*"))

        result = self.run_install("--adapter", "typescript", TMPDIR=str(long_tmp))
        self.assertEqual(result.returncode, 0, result.stderr)

        self.assertEqual(
            self.destination().read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )
        binary = self.family_dir() / "bin" / "valado-typescript-collector"
        self.assertEqual(binary.read_bytes(), typescript_binary(version, "darwin_arm64"))
        self.assertEqual(
            self.verified_signatures(),
            ["SHA256SUMS.sig", "TYPESCRIPT_SHA256SUMS.sig"],
        )
        self.assertEqual(list(long_tmp.glob("valado-install.*")), [])
        self.assertEqual(list(self.bin_dir().glob(".valado-install.*")), [])
        self.assertEqual(list(self.family_parent().glob(".valado-typescript.*")), [])
        self.assertEqual(set(SYSTEM_TEMP_DIR.glob("valado-gpg.*")), existing_gpg_homes)

    def test_failed_typescript_signature_never_completes_preparation(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        self.typescript_status.write_text(
            "[GNUPG:] BADSIG A23DAFF82D91392D bad\n", encoding="utf-8"
        )
        result = self.run_install("--adapter", "typescript")
        self.assert_failed(result, "TypeScript collector was not prepared")
        self.assertIn("valado core remains installed", result.stderr)
        self.assertIn("GPG", result.stderr)
        self.assertEqual(
            self.destination().read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )
        self.assert_typescript_absent()
        self.assertNotIn("Prepared the TypeScript collector", result.stdout)
        self.assert_clean()

    def test_typescript_family_integrity_failures_have_no_fallback(self) -> None:
        require_real_gpg()
        version = self.default_version
        cases = (
            "missing-manifest",
            "missing-entry",
            "duplicate-entry",
            "extra-entry",
            "wrong-digest",
            "bad-archive",
            "missing-archive",
        )
        for index, case in enumerate(cases):
            with self.subTest(case=case):
                self.make_typescript_release(version)
                lines = self.typescript_manifest_lines(version)
                selected = typescript_archive_name(version, "darwin_arm64")
                if case == "missing-manifest":
                    (self.fixtures / "TYPESCRIPT_SHA256SUMS").unlink()
                elif case == "missing-entry":
                    self.write_typescript_manifest_lines(
                        [line for line in lines if not line.endswith(selected)]
                    )
                elif case == "duplicate-entry":
                    self.write_typescript_manifest_lines([lines[0], *lines])
                elif case == "extra-entry":
                    self.write_typescript_manifest_lines(
                        [*lines, f"{'a' * 64}  valado-typescript_0.1.0_freebsd_amd64.tar.gz"]
                    )
                elif case == "wrong-digest":
                    lines[1] = f"{'0' * 64}  {selected}"
                    self.write_typescript_manifest_lines(lines)
                elif case == "bad-archive":
                    (self.fixtures / selected).write_bytes(b"tampered typescript archive")
                else:
                    (self.fixtures / selected).unlink()

                bin_dir = self.root / f"integrity-bin-{index}"
                base = self.root / f"integrity-xdg-{index}"
                result = self.run_install(
                    "--adapter",
                    "typescript",
                    "--bin-dir",
                    str(bin_dir),
                    XDG_DATA_HOME=str(base),
                )
                self.assert_failed(result)
                self.assertIn("TypeScript collector was not prepared", result.stderr)
                self.assertEqual(
                    self.destination(bin_dir).read_bytes(),
                    f"binary:{version}:darwin_arm64\n".encode(),
                )
                self.assert_typescript_absent(base)

    def test_installer_prepares_without_executing_or_runtime_tools(self) -> None:
        require_real_gpg()
        version = self.default_version
        self.make_typescript_release(version)
        marker = self.home / "typescript-executed"
        content = f'#!/bin/sh\nprintf executed > "{marker}"\n'.encode()
        entries = replace_entry(
            typescript_entries(version, "darwin_arm64"),
            "bin/valado-typescript-collector",
            TarEntry("bin/valado-typescript-collector", data=content),
        )
        self.set_typescript_archive(version, "darwin_arm64", entries)

        result = self.run_install("--adapter", "typescript")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertFalse(marker.exists())
        self.assertTrue(self.family_dir().is_dir())

        digest_tool = next(
            tool for tool in ("sha256sum", "shasum", "openssl") if shutil.which(tool)
        )
        environment = self.restricted_environment(
            "typescript-restricted",
            (*BASE_TOOLS, digest_tool),
        )
        restricted_dir = Path(environment["PATH"])
        (restricted_dir / "gpg").symlink_to(self.fake_bin / "gpg")
        bin_dir = self.root / "restricted-bin"
        base = self.root / "restricted-xdg"
        environment["XDG_DATA_HOME"] = str(base)
        result = self.run_install(
            "--adapter=typescript",
            "--bin-dir",
            str(bin_dir),
            environment=environment,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertFalse(marker.exists())
        self.assertTrue(self.family_dir(base).is_dir())

"""Behavior tests for strict native installer signature and key binding."""

from __future__ import annotations

import re
import shutil
import subprocess
import tempfile
from pathlib import Path
from typing import ClassVar

from test_install_key_support import TestKey, generate_test_key, require_real_gpg, run_gpg
from test_installer_support import INSTALL, InstallerTestSupport
from test_release_fixtures import PUBLIC_KEY

INSTALLER_GPG_TEMP_DIR = Path("/tmp")  # noqa: S108 - install.sh uses this path


class SignatureInstallTests(InstallerTestSupport):
    gpg_root: ClassVar[Path]
    gpg_home: ClassVar[Path]
    first_key: ClassVar[TestKey]
    second_key: ClassVar[TestKey]
    primary_only_key: ClassVar[TestKey]

    @classmethod
    def setUpClass(cls) -> None:
        require_real_gpg()
        cls.gpg_root = Path(tempfile.mkdtemp())
        cls.gpg_home = cls.gpg_root / "gnupg"
        cls.gpg_home.mkdir(mode=0o700)
        cls.first_key = generate_test_key(
            cls.gpg_home,
            "Valado Installer Test First <installer-first@test.invalid>",
            signing=True,
        )
        cls.second_key = generate_test_key(
            cls.gpg_home,
            "Valado Installer Test Second <installer-second@test.invalid>",
            signing=True,
        )
        cls.primary_only_key = generate_test_key(
            cls.gpg_home,
            "Valado Installer Test Primary <installer-primary@test.invalid>",
            signing=False,
        )

    @classmethod
    def tearDownClass(cls) -> None:
        gpgconf = shutil.which("gpgconf")
        if gpgconf is not None:
            subprocess.run(  # noqa: S603 - local gpgconf; fixed args, temp home
                [gpgconf, "--homedir", str(cls.gpg_home), "--kill", "all"],
                check=False,
                capture_output=True,
            )
        shutil.rmtree(cls.gpg_root, ignore_errors=True)

    def copy_installer(
        self,
        *,
        key: TestKey,
        subkey: str | None = None,
        digest: str | None = None,
    ) -> Path:
        content = INSTALL.read_text(encoding="utf-8")
        replacements = (
            ("EXPECTED_PRIMARY_FINGERPRINT", key.primary),
            ("EXPECTED_SIGNING_SUBKEY_FINGERPRINT", subkey or key.subkey),
            ("EXPECTED_PUBLIC_KEY_SHA256", digest or key.digest),
        )
        for name, value in replacements:
            pattern = re.compile(rf'^{name}="[^"]*"', re.MULTILINE)
            content, count = pattern.subn(f'{name}="{value}"', content)
            self.assertEqual(count, 1)
        script = self.root / "install-test.sh"
        self.write_executable(script, content)
        return script

    def write_certificate(self, key: TestKey) -> None:
        self.write_fixture("public.asc", key.certificate)

    def sign_manifest(self, key: TestKey, manifest: Path | None = None) -> None:
        selected_manifest = manifest or (self.fixtures / "SHA256SUMS")
        result = run_gpg(
            self.gpg_home,
            "--yes",
            "--local-user",
            f"{key.subkey}!",
            "--detach-sign",
            "--output",
            str(self.fixtures / "SHA256SUMS.sig"),
            str(selected_manifest),
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def prepare_signed_release(
        self,
        *,
        key: TestKey,
        script_key: TestKey | None = None,
        sign_key: TestKey | None = None,
        subkey: str | None = None,
        digest: str | None = None,
    ) -> Path:
        version = self.default_version
        self.make_release(version)
        self.write_certificate(key)
        self.sign_manifest(sign_key or key)
        return self.copy_installer(
            key=script_key or key,
            subkey=subkey,
            digest=digest,
        )

    def test_valid_strict_signature_with_disposable_anchor(self) -> None:
        script = self.prepare_signed_release(key=self.first_key)
        existing_gpg_homes = set(INSTALLER_GPG_TEMP_DIR.glob("valado-gpg.*"))
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            set(INSTALLER_GPG_TEMP_DIR.glob("valado-gpg.*")) - existing_gpg_homes, set()
        )
        self.assertEqual(
            self.destination().read_bytes(),
            f"binary:{self.default_version}:darwin_arm64\n".encode(),
        )
        self.assertIn("OpenPGP signature verified", result.stdout)
        self.assertEqual(
            self.curl_lines(),
            [
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/SHA256SUMS",
                "https://raw.githubusercontent.com/soulcodex/valado/"
                f"{self.default_version}/release/public.asc",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/SHA256SUMS.sig",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/"
                f"{self.archive_name(self.default_version, 'darwin_arm64')}",
            ],
        )
        self.assertFalse((self.home / ".gnupg").exists())
        self.assert_clean()

    def test_invalid_signature_rejected_before_archive_download(self) -> None:
        script = self.prepare_signed_release(key=self.first_key)
        with (self.fixtures / "SHA256SUMS").open("a", encoding="utf-8") as manifest:
            manifest.write("tampered\n")
        existing_gpg_homes = set(INSTALLER_GPG_TEMP_DIR.glob("valado-gpg.*"))
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result, "GPG")
        self.assertEqual(
            set(INSTALLER_GPG_TEMP_DIR.glob("valado-gpg.*")) - existing_gpg_homes, set()
        )
        self.assertNotIn(
            self.archive_name(self.default_version, "darwin_arm64"),
            "\n".join(self.curl_lines()),
        )
        self.assert_not_installed()

    def test_missing_signature_assets(self) -> None:
        for name in ("SHA256SUMS.sig", "public.asc"):
            with self.subTest(asset=name):
                script = self.prepare_signed_release(key=self.first_key)
                (self.fixtures / name).unlink()
                result = self.run_install(
                    "--version",
                    self.default_version,
                    "--strict-signature",
                    script=script,
                )
                self.assert_failed(result, "download failed")
                self.assert_not_installed()
                self.reset_curl_log()

    def test_wrong_public_key_digest(self) -> None:
        script = self.prepare_signed_release(
            key=self.second_key,
            script_key=self.first_key,
            sign_key=self.second_key,
        )
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result, "pinned digest")
        self.assert_not_installed()

    def test_signature_from_wrong_signing_key(self) -> None:
        script = self.prepare_signed_release(
            key=self.first_key,
            sign_key=self.second_key,
        )
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result, "GPG")
        self.assert_not_installed()

    def test_missing_signing_subkey_binding(self) -> None:
        script = self.prepare_signed_release(
            key=self.primary_only_key,
            script_key=self.primary_only_key,
            sign_key=self.second_key,
            subkey=self.second_key.subkey,
        )
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result, "bound signing subkey")
        self.assert_not_installed()

    def test_wrong_expected_primary_key(self) -> None:
        script = self.prepare_signed_release(
            key=self.second_key,
            script_key=self.first_key,
            sign_key=self.second_key,
            digest=self.second_key.digest,
        )
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result)
        self.assert_not_installed()

    def test_strict_failure_preserves_existing_binary(self) -> None:
        script = self.prepare_signed_release(key=self.first_key)
        bin_dir = self.root / "strict-preserve"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")
        (self.fixtures / "SHA256SUMS.sig").write_bytes(b"invalid signature")
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            "--bin-dir",
            str(bin_dir),
            "--force",
            script=script,
        )
        self.assert_failed(result, "GPG")
        self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")
        self.assert_clean(bin_dir)

    def test_production_public_key_binding_is_real(self) -> None:
        version = self.default_version
        self.make_release(version)
        self.write_fixture("public.asc", PUBLIC_KEY.read_bytes())
        self.write_fixture("SHA256SUMS.sig", b"not a signature")
        result = self.run_install(
            "--version",
            version,
            "--strict-signature",
        )
        self.assert_failed(result, "GPG")
        self.assertNotIn("pinned digest", result.stderr)
        self.assertNotIn("bound signing subkey", result.stderr)
        self.assert_not_installed()

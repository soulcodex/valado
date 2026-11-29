"""Behavior tests for strict native installer signature and key binding."""

from __future__ import annotations

import hashlib
import os
import re
import shutil
import subprocess
import tempfile
import unittest
from dataclasses import dataclass
from pathlib import Path

from test_installer_support import INSTALL, REAL_GPG, InstallerTestSupport
from test_release_support import PUBLIC_KEY

GPG_FINGERPRINT_FIELD_INDEX = 9

INSTALLER_GPG_TEMP_DIR = Path("/tmp")  # noqa: S108 - install.sh uses this path

FAKE_GPG = """\
#!/usr/bin/env python3
import os
import sys

args = sys.argv[1:]
if "--verify" in args:
    with open(os.environ["FAKE_GPG_STATUS"], encoding="utf-8") as fixture:
        sys.stdout.write(fixture.read())
    sys.exit(int(os.environ.get("FAKE_GPG_EXIT", "0")))
real = os.environ["REAL_GPG"]
os.execv(real, [real, *args])
"""


@dataclass(frozen=True)
class TestKey:
    primary: str
    subkey: str
    certificate: bytes
    digest: str


def require_real_gpg() -> str:
    if REAL_GPG is None:
        raise unittest.SkipTest("gpg is required for installer signature tests")
    return REAL_GPG


def gpg_environment(home: Path) -> dict[str, str]:
    environment = dict(os.environ)
    environment["GNUPGHOME"] = str(home)
    environment.pop("GPG_AGENT_INFO", None)
    return environment


def run_gpg(home: Path, *arguments: str) -> subprocess.CompletedProcess[str]:
    return subprocess.run(  # noqa: S603 - local gpg from test PATH; test-owned args
        [
            require_real_gpg(),
            "--homedir",
            str(home),
            "--batch",
            "--pinentry-mode",
            "loopback",
            "--passphrase",
            "",
            *arguments,
        ],
        check=False,
        capture_output=True,
        text=True,
        env=gpg_environment(home),
    )


def gpg_fingerprints(home: Path, key: str) -> tuple[str, str]:
    result = run_gpg(home, "--with-colons", "--list-keys", key)
    if result.returncode != 0:
        raise RuntimeError(result.stderr)
    primary = ""
    subkey = ""
    current = ""
    for line in result.stdout.splitlines():
        fields = line.split(":")
        if fields[0] in ("pub", "sec"):
            current = "primary"
        elif fields[0] in ("sub", "ssb"):
            current = "sub"
        elif fields[0] == "fpr" and len(fields) > GPG_FINGERPRINT_FIELD_INDEX:
            if current == "primary" and not primary:
                primary = fields[GPG_FINGERPRINT_FIELD_INDEX]
            elif current == "sub" and not subkey:
                subkey = fields[GPG_FINGERPRINT_FIELD_INDEX]
    if not primary:
        raise RuntimeError("generated test key has no primary fingerprint")
    return primary, subkey


def generate_test_key(home: Path, uid: str, *, signing: bool) -> TestKey:
    result = run_gpg(home, "--quick-generate-key", uid, "ed25519", "cert", "0")
    if result.returncode != 0:
        raise RuntimeError(result.stderr)
    primary, _ = gpg_fingerprints(home, uid)
    if signing:
        result = run_gpg(home, "--quick-add-key", primary, "ed25519", "sign", "0")
        if result.returncode != 0:
            raise RuntimeError(result.stderr)
    primary, subkey = gpg_fingerprints(home, primary)
    exported = subprocess.run(  # noqa: S603 - local gpg; generated key ID, temp home
        [
            require_real_gpg(),
            "--homedir",
            str(home),
            "--batch",
            "--armor",
            "--export",
            primary,
        ],
        check=False,
        capture_output=True,
        env=gpg_environment(home),
    )
    if exported.returncode != 0 or not exported.stdout:
        raise RuntimeError("cannot export generated test key")
    if signing and not subkey:
        raise RuntimeError("generated test key has no signing subkey")
    return TestKey(
        primary=primary,
        subkey=subkey,
        certificate=exported.stdout,
        digest=hashlib.sha256(exported.stdout).hexdigest(),
    )


def valid_status(subkey: str, primary: str) -> str:
    return (
        "[GNUPG:] NEWSIG\n"
        "[GNUPG:] KEY_CONSIDERED "
        f"{primary} 0\n"
        "[GNUPG:] GOODSIG A23DAFF82D91392D Installer Test\n"
        f"[GNUPG:] VALIDSIG {subkey} 2026-11-28 1795899189 0 4 0 22 10 00 {primary}\n"
        "[GNUPG:] TRUST_UNDEFINED 0 pgp\n"
    )


def install_constant(name: str) -> str:
    match = re.search(rf'^{name}="([^"]+)"', INSTALL.read_text(encoding="utf-8"), re.MULTILINE)
    if match is None:
        raise AssertionError(f"install.sh does not declare {name}")
    return match.group(1)


class SignatureInstallTests(InstallerTestSupport):
    gpg_temporary: tempfile.TemporaryDirectory[str]
    gpg_home: Path
    first_key: TestKey
    second_key: TestKey
    primary_only_key: TestKey

    @classmethod
    def setUpClass(cls) -> None:
        require_real_gpg()
        cls.gpg_temporary = tempfile.TemporaryDirectory()
        cls.gpg_home = Path(cls.gpg_temporary.name) / "gnupg"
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
        cls.gpg_temporary.cleanup()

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

    def test_gpg_status_must_be_exact(self) -> None:
        require_real_gpg()
        version = self.default_version
        primary = install_constant("EXPECTED_PRIMARY_FINGERPRINT")
        subkey = install_constant("EXPECTED_SIGNING_SUBKEY_FINGERPRINT")
        self.make_release(version)
        self.write_fixture("public.asc", PUBLIC_KEY.read_bytes())
        self.write_fixture("SHA256SUMS.sig", b"stub signature")
        self.write_executable(self.fake_bin / "gpg", FAKE_GPG)
        status_file = self.root / "gpg-status.txt"
        cases = {
            "valid": (valid_status(subkey, primary), "0", True),
            "exit-failure": (valid_status(subkey, primary), "1", False),
            "duplicate-validsig": (valid_status(subkey, primary) * 2, "0", False),
            "wrong-primary": (valid_status(subkey, "0" * 40), "0", False),
            "forbidden-status": (
                "[GNUPG:] NO_PUBKEY 0CDE73F1F87D01DB\n" + valid_status(subkey, primary),
                "0",
                False,
            ),
            "no-validsig": ("[GNUPG:] NEWSIG\n", "0", False),
        }
        for index, (name, (status, exit_code, should_succeed)) in enumerate(cases.items()):
            with self.subTest(case=name):
                self.reset_curl_log()
                status_file.write_text(status, encoding="utf-8")
                bin_dir = self.root / f"status-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--strict-signature",
                    "--bin-dir",
                    str(bin_dir),
                    FAKE_GPG_STATUS=str(status_file),
                    FAKE_GPG_EXIT=exit_code,
                )
                if should_succeed:
                    self.assertEqual(result.returncode, 0, result.stderr)
                    self.assertTrue(self.destination(bin_dir).exists())
                else:
                    self.assert_failed(result)
                    self.assert_not_installed(bin_dir)

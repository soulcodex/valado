"""Installer tests for exact GnuPG verification status parsing."""

from __future__ import annotations

import re

from test_install_key_support import require_real_gpg
from test_installer_support import INSTALL, InstallerTestSupport
from test_release_fixtures import PUBLIC_KEY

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


class GpgStatusInstallTests(InstallerTestSupport):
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

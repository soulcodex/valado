"""Disposable GnuPG key helpers for installer signature tests."""

from __future__ import annotations

import hashlib
import os
import subprocess
import unittest
from dataclasses import dataclass
from pathlib import Path

from test_installer_support import REAL_GPG

GPG_FINGERPRINT_FIELD_INDEX = 9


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

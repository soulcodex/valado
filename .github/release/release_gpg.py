"""GPG trust anchors, keyring, and signature verification."""

from __future__ import annotations

import contextlib
import os
import shutil
import tempfile
from collections.abc import Iterator
from pathlib import Path

from verification_support import fail, run_command, sha256_file

EXPECTED_PRIMARY_FINGERPRINT = "1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB"
EXPECTED_SIGNING_SUBKEY_FINGERPRINT = "F9CD055DC254F2154F47AF4FA23DAFF82D91392D"
EXPECTED_PUBLIC_KEY_SHA256 = "030ce2568ab391b652e61ccc98f1acf6851d3c6df14e59ba219afc58b2bdf48b"


def require_regular_file(path: Path, label: str) -> None:
    if path.is_symlink() or not path.is_file():
        fail(f"{label} is missing, not a regular file, or a symlink: {path}")


def validate_public_key(path: Path) -> None:
    require_regular_file(path, "public key")
    actual = sha256_file(path)
    if actual != EXPECTED_PUBLIC_KEY_SHA256:
        fail(f"public key digest {actual} does not match the repository trust anchor")


@contextlib.contextmanager
def public_keyring(public_key: Path) -> Iterator[Path]:
    validate_public_key(public_key)
    home = Path(tempfile.mkdtemp(prefix="valado-gpg-", dir="/tmp"))
    try:
        run_command(
            ["gpg", "--homedir", str(home), "--batch", "--no-tty", "--import", str(public_key)],
            label="import public key",
        )
        yield home
    finally:
        shutil.rmtree(home, ignore_errors=True)


def gpg_records(output: str) -> list[dict[str, object]]:
    records: list[dict[str, object]] = []
    current: dict[str, object] | None = None
    for line in output.splitlines():
        fields = line.split(":")
        if not fields:
            continue
        kind = fields[0]
        if kind in {"pub", "sec", "sub", "ssb"}:
            current = {"kind": kind, "fields": fields, "fingerprint": None, "signatures": []}
            records.append(current)
        elif kind == "fpr" and current is not None and len(fields) > 9:
            current["fingerprint"] = fields[9].upper()
        elif kind == "sig" and current is not None:
            signatures = current["signatures"]
            if not isinstance(signatures, list):
                fail("internal GPG signature record is malformed")
            signatures.append(fields)
    return records


def verify_public_key_binding(home: Path) -> None:
    output = run_command(
        [
            "gpg",
            "--homedir",
            str(home),
            "--batch",
            "--with-colons",
            "--check-sigs",
            EXPECTED_PRIMARY_FINGERPRINT,
        ],
        label="check public key signatures",
    ).stdout
    records = gpg_records(output)
    primaries = [
        record
        for record in records
        if record["kind"] == "pub" and record["fingerprint"] == EXPECTED_PRIMARY_FINGERPRINT
    ]
    subkeys = [
        record
        for record in records
        if record["kind"] == "sub" and record["fingerprint"] == EXPECTED_SIGNING_SUBKEY_FINGERPRINT
    ]
    if len(primaries) != 1:
        fail("repository public key does not contain exactly one expected primary key")
    if len(subkeys) != 1:
        fail("repository public key does not contain exactly one expected signing subkey")

    primary = primaries[0]
    subkey = subkeys[0]
    primary_fields = primary["fields"]
    subkey_fields = subkey["fields"]
    if not isinstance(primary_fields, list) or not isinstance(subkey_fields, list):
        fail("GPG key records are malformed")
    if len(primary_fields) <= 11 or len(subkey_fields) <= 11:
        fail("GPG key records are missing capability fields")
    if "s" not in subkey_fields[11]:
        fail("expected signing subkey does not advertise the signing capability")

    def has_valid_primary_signature(record: dict[str, object]) -> bool:
        signatures = record["signatures"]
        if not isinstance(signatures, list):
            fail("GPG signature records are malformed")
        for signature in signatures:
            if not isinstance(signature, list) or len(signature) < 2:
                continue
            if signature[1] != "!":
                continue
            if any(str(field).upper() == EXPECTED_PRIMARY_FINGERPRINT for field in signature):
                return True
        return False

    if not has_valid_primary_signature(primary):
        fail("primary key self-signature is not valid")
    if not has_valid_primary_signature(subkey):
        fail("signing subkey binding signature is not valid")


def parse_gpg_status(output: str) -> None:
    valid_signatures: list[list[str]] = []
    forbidden = {
        "BADSIG",
        "ERRSIG",
        "EXPSIG",
        "EXPKEYSIG",
        "REVKEYSIG",
        "NO_PUBKEY",
        "FAILURE",
    }
    for line in output.splitlines():
        if not line.startswith("[GNUPG:] "):
            continue
        parts = line[len("[GNUPG:] ") :].split()
        if not parts:
            continue
        if parts[0] in forbidden:
            fail(f"GPG reported {parts[0]}")
        if parts[0] == "VALIDSIG":
            valid_signatures.append(parts)
    if len(valid_signatures) != 1:
        fail("expected exactly one GPG VALIDSIG status")
    fields = valid_signatures[0]
    if len(fields) < 11:
        fail("GPG VALIDSIG status does not include the primary-key fingerprint")
    if fields[1].upper() != EXPECTED_SIGNING_SUBKEY_FINGERPRINT:
        fail("signature was not made by the expected signing subkey")
    if fields[-1].upper() != EXPECTED_PRIMARY_FINGERPRINT:
        fail("signature is not bound to the expected primary key")


def verify_detached_signature(public_key: Path, manifest: Path, signature: Path) -> None:
    with public_keyring(public_key) as home:
        verify_public_key_binding(home)
        require_regular_file(manifest, "checksum manifest")
        require_regular_file(signature, "checksum signature")
        process = run_command(
            [
                "gpg",
                "--homedir",
                str(home),
                "--batch",
                "--no-tty",
                "--no-auto-key-retrieve",
                "--status-fd",
                "1",
                "--verify",
                str(signature),
                str(manifest),
            ],
            label="verify checksum signature",
            check=False,
        )
        parse_gpg_status(process.stdout)
        if process.returncode != 0:
            fail("GPG rejected the checksum signature")


def verify_signing_key(public_key: Path) -> None:
    primary = os.environ.get("VALADO_GPG_PRIMARY_FINGERPRINT", "")
    subkey = os.environ.get("VALADO_GPG_SIGNING_FINGERPRINT", "")
    if primary.upper() != EXPECTED_PRIMARY_FINGERPRINT:
        fail("VALADO_GPG_PRIMARY_FINGERPRINT does not match the release trust anchor")
    if subkey.upper() != EXPECTED_SIGNING_SUBKEY_FINGERPRINT:
        fail("VALADO_GPG_SIGNING_FINGERPRINT does not match the release trust anchor")
    if not os.environ.get("GNUPGHOME"):
        fail("GNUPGHOME must name the isolated signing key home")

    output = run_command(
        [
            "gpg",
            "--batch",
            "--with-colons",
            "--list-secret-keys",
            EXPECTED_SIGNING_SUBKEY_FINGERPRINT,
        ],
        label="list signing secret key",
    ).stdout
    records = gpg_records(output)
    primary_secrets = [
        record
        for record in records
        if record["kind"] == "sec" and record["fingerprint"] == EXPECTED_PRIMARY_FINGERPRINT
    ]
    subkey_secrets = [
        record
        for record in records
        if record["kind"] == "ssb" and record["fingerprint"] == EXPECTED_SIGNING_SUBKEY_FINGERPRINT
    ]
    if len(primary_secrets) != 1:
        fail("isolated GPG home does not contain the expected primary secret key")
    if len(subkey_secrets) != 1:
        fail("isolated GPG home does not contain the expected signing secret subkey")
    fields = subkey_secrets[0]["fields"]
    if not isinstance(fields, list) or len(fields) <= 11:
        fail("GPG secret key record is malformed")
    if "s" not in fields[11]:
        fail("expected signing secret subkey does not advertise the signing capability")

    with public_keyring(public_key) as home:
        verify_public_key_binding(home)

"""Behavior tests for signing-key verification."""

from __future__ import annotations

from test_release_fixtures import GPG_KEY_LISTING_WITHOUT_SUBKEY, PUBLIC_KEY
from test_release_support import ReleaseVerificationTest


class SigningKeyTests(ReleaseVerificationTest):
    def test_valid_signing_key(self) -> None:
        result = self.run_verify(
            "signing-key",
            "--public-key",
            str(PUBLIC_KEY),
            VALADO_GPG_PRIMARY_FINGERPRINT="1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB",
            VALADO_GPG_SIGNING_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D",
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_wrong_primary_variable(self) -> None:
        result = self.run_verify(
            "signing-key",
            VALADO_GPG_PRIMARY_FINGERPRINT="0" * 40,
            VALADO_GPG_SIGNING_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("VALADO_GPG_PRIMARY_FINGERPRINT", result.stderr)

    def test_missing_subkey_secret(self) -> None:
        self.secret.write_text(GPG_KEY_LISTING_WITHOUT_SUBKEY, encoding="utf-8")
        result = self.run_verify(
            "signing-key",
            VALADO_GPG_PRIMARY_FINGERPRINT="1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB",
            VALADO_GPG_SIGNING_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("signing secret subkey", result.stderr)

    def test_requires_isolated_home(self) -> None:
        result = self.run_verify(
            "signing-key",
            VALADO_GPG_PRIMARY_FINGERPRINT="1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB",
            VALADO_GPG_SIGNING_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D",
            GNUPGHOME="",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("GNUPGHOME", result.stderr)

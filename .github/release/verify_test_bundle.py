"""Behavior tests for local bundle verification."""

from __future__ import annotations

from release_test_support import (
    PUBLIC_KEY,
    SHA,
    TARGETS,
    TAG,
    VALID_STATUS,
    ReleaseVerificationTest,
)


class BundleTests(ReleaseVerificationTest):
    def test_valid_bundle(self) -> None:
        bundle = self.make_bundle()
        result = self.run_verify(
            "bundle",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--public-key",
            str(PUBLIC_KEY),
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "")

    def test_missing_archive(self) -> None:
        bundle = self.make_bundle()
        (bundle / f"valado_0.1.0_{TARGETS[0]}.tar.gz").unlink()
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("six expected files", result.stderr)

    def test_extra_file(self) -> None:
        bundle = self.make_bundle()
        (bundle / "extra.txt").write_text("extra", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("six expected files", result.stderr)

    def test_tampered_archive(self) -> None:
        bundle = self.make_bundle()
        (bundle / f"valado_0.1.0_{TARGETS[0]}.tar.gz").write_bytes(b"tampered")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("does not match the checksum manifest", result.stderr)

    def test_missing_manifest_entry(self) -> None:
        bundle = self.make_bundle()
        manifest = bundle / "SHA256SUMS"
        lines = manifest.read_text(encoding="utf-8").splitlines()
        manifest.write_text("\n".join(lines[:-1]) + "\n", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly four entries", result.stderr)

    def test_extra_manifest_entry(self) -> None:
        bundle = self.make_bundle()
        manifest = bundle / "SHA256SUMS"
        with manifest.open("a", encoding="utf-8") as output:
            output.write(f"{'0' * 64}  extra.tar.gz\n")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly four entries", result.stderr)

    def test_duplicate_manifest_entry(self) -> None:
        bundle = self.make_bundle()
        manifest = bundle / "SHA256SUMS"
        lines = manifest.read_text(encoding="utf-8").splitlines()
        lines[1] = lines[0]
        manifest.write_text("\n".join(lines) + "\n", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate archive", result.stderr)

    def test_manifest_path_traversal(self) -> None:
        bundle = self.make_bundle()
        manifest = bundle / "SHA256SUMS"
        lines = manifest.read_text(encoding="utf-8").splitlines()
        lines[0] = f"{'0' * 64}  ../valado_0.1.0_darwin_amd64.tar.gz"
        manifest.write_text("\n".join(lines) + "\n", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unexpected line", result.stderr)

    def test_wrong_tag_names(self) -> None:
        bundle = self.make_bundle(version="0.2.0")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing", result.stderr)

    def test_rejects_non_strict_tag(self) -> None:
        bundle = self.make_bundle()
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", "v0.1", "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("strict vX.Y.Z", result.stderr)

    def test_bad_signature(self) -> None:
        bundle = self.make_bundle()
        self.status.write_text("[GNUPG:] BADSIG A23DAFF82D91392D Valado\n", encoding="utf-8")
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("BADSIG", result.stderr)

    def test_wrong_signing_subkey(self) -> None:
        bundle = self.make_bundle()
        self.status.write_text(
            VALID_STATUS.replace("F9CD055DC254F2154F47AF4FA23DAFF82D91392D", "0" * 40).replace(
                "A23DAFF82D91392D", "0" * 16
            ),
            encoding="utf-8",
        )
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("expected signing subkey", result.stderr)

    def test_wrong_primary(self) -> None:
        bundle = self.make_bundle()
        self.status.write_text(
            VALID_STATUS.replace(
                "1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB",
                "0" * 40,
            ),
            encoding="utf-8",
        )
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("expected primary key", result.stderr)

    def test_gpg_failure_exit(self) -> None:
        bundle = self.make_bundle()
        result = self.run_verify(
            "bundle",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            FAKE_GPG_EXIT="1",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("GPG rejected", result.stderr)

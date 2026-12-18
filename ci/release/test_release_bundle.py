"""Behavior tests for local bundle verification."""

from __future__ import annotations

from pathlib import Path

from test_release_fixtures import (
    GO_LICENSE,
    GO_PATENTS,
    PUBLIC_KEY,
    SHA,
    TAG,
    TARGETS,
    VALID_STATUS,
)
from test_release_support import ReleaseVerificationTest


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

    def test_missing_go_license(self) -> None:
        bundle = self.make_bundle()
        name = f"valado_0.1.0_{TARGETS[0]}.tar.gz"
        self.set_archive(bundle, name, self.archive_entries(omit=GO_LICENSE))
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing a Go text", result.stderr)
        self.assertIn(GO_LICENSE, result.stderr)

    def test_missing_go_text_in_last_archive(self) -> None:
        bundle = self.make_bundle()
        name = f"valado_0.1.0_{TARGETS[-1]}.tar.gz"
        self.set_archive(bundle, name, self.archive_entries(omit=GO_PATENTS))
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing a Go text", result.stderr)
        self.assertIn(GO_PATENTS, result.stderr)

    def test_changed_go_patents_is_accepted(self) -> None:
        bundle = self.make_bundle()
        name = f"valado_0.1.0_{TARGETS[0]}.tar.gz"
        entries = [
            (entry_name, b"selected patents\n" if entry_name == GO_PATENTS else content)
            for entry_name, content in self.archive_entries()
        ]
        self.set_archive(bundle, name, entries)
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

    def test_empty_go_patents_is_rejected(self) -> None:
        bundle = self.make_bundle()
        name = f"valado_0.1.0_{TARGETS[0]}.tar.gz"
        entries = [
            (entry_name, b"" if entry_name == GO_PATENTS else content)
            for entry_name, content in self.archive_entries()
        ]
        self.set_archive(bundle, name, entries)
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Go text is empty", result.stderr)
        self.assertIn(GO_PATENTS, result.stderr)

    def test_nonregular_go_license_is_rejected(self) -> None:
        bundle = self.make_bundle()
        name = f"valado_0.1.0_{TARGETS[0]}.tar.gz"
        self.set_archive(
            bundle,
            name,
            self.archive_entries(omit=GO_LICENSE),
            directories=(GO_LICENSE,),
        )
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("not a regular file", result.stderr)
        self.assertIn(GO_LICENSE, result.stderr)

    def test_duplicate_go_license(self) -> None:
        bundle = self.make_bundle()
        name = f"valado_0.1.0_{TARGETS[0]}.tar.gz"
        entries = self.archive_entries()
        entries.append((GO_LICENSE, self.go_texts()[GO_LICENSE]))
        self.set_archive(bundle, name, entries)
        result = self.run_verify("bundle", "--bundle", str(bundle), "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate Go text", result.stderr)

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


class SnapshotTests(ReleaseVerificationTest):
    VERSION = "0.0.0-SNAPSHOT-abc1234"

    def make_snapshot(self) -> Path:
        bundle = self.make_bundle(version=self.VERSION)
        (bundle / "SHA256SUMS.sig").unlink()
        return bundle

    def test_valid_snapshot_without_signature(self) -> None:
        bundle = self.make_snapshot()
        result = self.run_verify("snapshot", "--bundle", str(bundle))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "")

    def test_snapshot_missing_go_text(self) -> None:
        bundle = self.make_snapshot()
        name = f"valado_{self.VERSION}_{TARGETS[0]}.tar.gz"
        self.set_archive(bundle, name, self.archive_entries(omit=GO_PATENTS))
        result = self.run_verify("snapshot", "--bundle", str(bundle))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing a Go text", result.stderr)
        self.assertIn(GO_PATENTS, result.stderr)

    def test_snapshot_rejects_signature(self) -> None:
        bundle = self.make_bundle(version=self.VERSION)
        result = self.run_verify("snapshot", "--bundle", str(bundle))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("five expected files", result.stderr)

    def test_wrong_public_key_is_rejected(self) -> None:
        bundle = self.make_bundle()
        bad_key = self.root / "bad-public.asc"
        bad_key.write_text("not the repository key\n", encoding="utf-8")
        result = self.run_verify(
            "bundle",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--public-key",
            str(bad_key),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("public key digest", result.stderr)

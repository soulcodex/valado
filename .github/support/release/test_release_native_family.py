"""Behavior tests for exact native family verification."""

from __future__ import annotations

import json
from pathlib import Path

from release_native_archive import (
    BINARY_MEMBER,
    PROFILE_MEMBER,
    native_archive_name,
    serialize_json,
)
from test_release_fixtures import RELEASE_ID, REPO, SHA, TAG, TARGETS
from test_release_native_support import (
    DEP_TEXT_PATH,
    VERSION,
    RecipeHashes,
    native_members,
    refresh_manifest,
    replace_member,
    rewrite_members,
    write_family,
    write_raw_archive,
)
from test_release_support import ReleaseVerificationTest, asset, release

OTHER_SHA = "b" * 40


class NativeFamilyTests(ReleaseVerificationTest):
    def make_native(self, *, source_sha: str = SHA) -> Path:
        return write_family(self.root / "native", source_sha)

    def test_native_snapshot_accepts_exact_family(self) -> None:
        native = self.make_native()
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_native_snapshot_rejects_extra_member(self) -> None:
        native = self.make_native()
        archive = native / native_archive_name(VERSION, TARGETS[0])
        rewrite_members(archive, [*native_members(TARGETS[0]), ("extra.txt", b"extra", 0o644)])
        refresh_manifest(native)
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("member set is not closed", result.stderr)

    def test_native_snapshot_rejects_duplicate_member(self) -> None:
        native = self.make_native()
        archive = native / native_archive_name(VERSION, TARGETS[0])
        entries = native_members(TARGETS[0])
        write_raw_archive(archive, [*entries, ("LICENSE", b"duplicate", 0o644)])
        refresh_manifest(native)
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate member", result.stderr)

    def test_native_snapshot_rejects_tampered_binary(self) -> None:
        native = self.make_native()
        archive = native / native_archive_name(VERSION, TARGETS[0])
        rewrite_members(
            archive, replace_member(native_members(TARGETS[0]), BINARY_MEMBER, b"tampered")
        )
        refresh_manifest(native)
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("does not match the profile", result.stderr)

    def test_native_snapshot_rejects_text_tamper(self) -> None:
        native = self.make_native()
        archive = native / native_archive_name(VERSION, TARGETS[0])
        rewrite_members(archive, replace_member(native_members(TARGETS[0]), DEP_TEXT_PATH, b"x"))
        refresh_manifest(native)
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("supplier text digest", result.stderr)

    def test_native_snapshot_rejects_manifest_mismatch(self) -> None:
        native = self.make_native()
        archive = native / native_archive_name(VERSION, TARGETS[0])
        rewrite_members(
            archive,
            native_members(TARGETS[0], hashes=RecipeHashes(manifest="d" * 64)),
        )
        refresh_manifest(native)
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("do not share one Cargo manifest", result.stderr)

    def test_native_snapshot_rejects_target_tamper(self) -> None:
        native = self.make_native()
        archive = native / native_archive_name(VERSION, TARGETS[0])
        members = native_members(TARGETS[0])
        profile = json.loads(dict((name, data) for name, data, _ in members)[PROFILE_MEMBER])
        profile["target"] = {"os": "linux", "arch": "arm64"}
        rewrite_members(archive, replace_member(members, PROFILE_MEMBER, serialize_json(profile)))
        refresh_manifest(native)
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("target does not match", result.stderr)

    def test_native_snapshot_rejects_source_mismatch(self) -> None:
        native = self.make_native()
        archive = native / native_archive_name(VERSION, TARGETS[0])
        rewrite_members(archive, native_members(TARGETS[0], source_sha=OTHER_SHA))
        refresh_manifest(native)
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("do not share one source SHA", result.stderr)

    def test_native_snapshot_rejects_missing_target(self) -> None:
        native = self.make_native()
        (native / native_archive_name(VERSION, TARGETS[-1])).unlink()
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing target archives", result.stderr)

    def test_native_snapshot_rejects_signature(self) -> None:
        native = self.make_native()
        (native / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        result = self.run_verify("native-snapshot", "--bundle", str(native))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("five expected files", result.stderr)

    def test_native_bundle_accepts_signed_family(self) -> None:
        native = self.make_native()
        (native / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        result = self.run_verify(
            "native-bundle", "--bundle", str(native), "--tag", TAG, "--sha", SHA
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_native_bundle_rejects_wrong_source(self) -> None:
        native = self.make_native()
        (native / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        result = self.run_verify(
            "native-bundle", "--bundle", str(native), "--tag", TAG, "--sha", OTHER_SHA
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("source SHA does not match", result.stderr)

    def test_complete_bundle_combines_two_families(self) -> None:
        core = self.make_bundle()
        native = self.make_native()
        (native / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        result = self.run_verify(
            "bundle",
            "--bundle",
            str(core),
            "--native-family",
            str(native),
            "--tag",
            TAG,
            "--sha",
            SHA,
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_complete_uploaded_release_accepts_twelve_assets(self) -> None:
        core = self.make_bundle()
        native = self.make_native()
        (native / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        assets = self.combined_assets(core, native)
        self.set_responses(self.remote_responses(assets))
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(core),
            "--native-family",
            str(native),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_complete_uploaded_release_rejects_extra_asset(self) -> None:
        core = self.make_bundle()
        native = self.make_native()
        (native / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        assets = self.combined_assets(core, native)
        assets.append(asset("extra.tar.gz", "d" * 64))
        self.set_responses(self.remote_responses(assets))
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(core),
            "--native-family",
            str(native),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unexpected asset", result.stderr)

    def combined_assets(self, core: Path, native: Path) -> list[dict[str, object]]:
        digests = {**self.bundle_digests(core), **self.bundle_digests(native)}
        return [asset(name, digests[name]) for name in sorted(digests)]

    def remote_responses(self, assets: list[dict[str, object]]) -> dict[str, object]:
        return {
            f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
            f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
            f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [assets],
            f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
        }

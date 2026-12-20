"""Behavior tests for exact TypeScript family verification."""

from __future__ import annotations

import json
from pathlib import Path

from release_typescript_archive import (
    BINARY_MEMBER,
    BUILD_MEMBER,
    PROFILE_MEMBER,
    serialize_json,
    typescript_archive_name,
)
from release_typescript_notices import RUST_LIBRARY_PATHS, TYPESCRIPT_NOTICE_PATH
from test_release_fixtures import RELEASE_ID, REPO, SHA, TAG, TARGETS
from test_release_support import ReleaseVerificationTest, asset, release
from test_release_typescript_support import (
    DEP_TEXT_PATH,
    VERSION,
    RecipeHashes,
    TypeScriptMemberOptions,
    refresh_manifest,
    replace_member,
    rewrite_members,
    typescript_members,
    write_family,
    write_legacy_family,
    write_raw_archive,
)

OTHER_SHA = "b" * 40


class TypeScriptFamilyTests(ReleaseVerificationTest):
    def make_typescript(self, *, source_sha: str = SHA) -> Path:
        return write_family(self.root / "typescript", source_sha)

    def test_typescript_snapshot_accepts_exact_family(self) -> None:
        typescript = self.make_typescript()
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_typescript_snapshot_rejects_extra_member(self) -> None:
        typescript = self.make_typescript()
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        rewrite_members(archive, [*typescript_members(TARGETS[0]), ("extra.txt", b"extra", 0o644)])
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("member set is not closed", result.stderr)

    def test_typescript_snapshot_rejects_duplicate_member(self) -> None:
        typescript = self.make_typescript()
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        entries = typescript_members(TARGETS[0])
        write_raw_archive(archive, [*entries, ("LICENSE", b"duplicate", 0o644)])
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate member", result.stderr)

    def test_typescript_snapshot_rejects_tampered_binary(self) -> None:
        typescript = self.make_typescript()
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        rewrite_members(
            archive, replace_member(typescript_members(TARGETS[0]), BINARY_MEMBER, b"tampered")
        )
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("does not match the profile", result.stderr)

    def test_typescript_snapshot_rejects_generated_notice_tamper(self) -> None:
        typescript = self.make_typescript()
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        rewrite_members(
            archive,
            replace_member(typescript_members(TARGETS[0]), TYPESCRIPT_NOTICE_PATH, b"changed\n"),
        )
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("notice digest does not match", result.stderr)

    def test_typescript_snapshot_rejects_empty_rust_library_text(self) -> None:
        typescript = self.make_typescript()
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        rewrite_members(
            archive,
            replace_member(typescript_members(TARGETS[0]), RUST_LIBRARY_PATHS[0], b""),
        )
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Rust library text is empty", result.stderr)

    def test_typescript_snapshot_rejects_unknown_build_schema(self) -> None:
        typescript = self.make_typescript()
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        members = typescript_members(TARGETS[0])
        build = json.loads(dict((name, data) for name, data, _ in members)[BUILD_MEMBER])
        build["schema"] = "valado-typescript-build/v3"
        rewrite_members(archive, replace_member(members, BUILD_MEMBER, serialize_json(build)))
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("schema is incompatible", result.stderr)

    def test_typescript_snapshot_accepts_legacy_v1_family(self) -> None:
        typescript = write_legacy_family(self.root / "legacy")
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_typescript_snapshot_rejects_previous_profile_label(self) -> None:
        for legacy in (False, True):
            with self.subTest(legacy=legacy):
                if legacy:
                    typescript = write_legacy_family(self.root / "legacy-old-profile")
                else:
                    typescript = self.make_typescript()
                archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
                members = typescript_members(
                    TARGETS[0], options=TypeScriptMemberOptions(legacy=legacy)
                )
                profile = json.loads(
                    dict((name, data) for name, data, _ in members)[PROFILE_MEMBER]
                )
                profile["profile"] = "oxc-static-v2"
                rewrite_members(
                    archive, replace_member(members, PROFILE_MEMBER, serialize_json(profile))
                )
                refresh_manifest(typescript)
                result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("profile is incompatible", result.stderr)

    def test_typescript_snapshot_rejects_legacy_supplier_text_tamper(self) -> None:
        typescript = write_legacy_family(self.root / "legacy-tamper")
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        legacy = TypeScriptMemberOptions(legacy=True)
        rewrite_members(
            archive,
            replace_member(typescript_members(TARGETS[0], options=legacy), DEP_TEXT_PATH, b"x"),
        )
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("supplier text digest", result.stderr)

    def test_typescript_snapshot_rejects_manifest_mismatch(self) -> None:
        typescript = self.make_typescript()
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        rewrite_members(
            archive,
            typescript_members(
                TARGETS[0],
                options=TypeScriptMemberOptions(hashes=RecipeHashes(manifest="d" * 64)),
            ),
        )
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("do not share one Cargo manifest", result.stderr)

    def test_typescript_snapshot_rejects_target_tamper(self) -> None:
        typescript = self.make_typescript()
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        members = typescript_members(TARGETS[0])
        profile = json.loads(dict((name, data) for name, data, _ in members)[PROFILE_MEMBER])
        profile["target"] = {"os": "linux", "arch": "arm64"}
        rewrite_members(archive, replace_member(members, PROFILE_MEMBER, serialize_json(profile)))
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("target does not match", result.stderr)

    def test_typescript_snapshot_rejects_source_mismatch(self) -> None:
        typescript = self.make_typescript()
        archive = typescript / typescript_archive_name(VERSION, TARGETS[0])
        rewrite_members(archive, typescript_members(TARGETS[0], source_sha=OTHER_SHA))
        refresh_manifest(typescript)
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("do not share one source SHA", result.stderr)

    def test_typescript_snapshot_rejects_missing_target(self) -> None:
        typescript = self.make_typescript()
        (typescript / typescript_archive_name(VERSION, TARGETS[-1])).unlink()
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing target archives", result.stderr)

    def test_typescript_snapshot_rejects_signature(self) -> None:
        typescript = self.make_typescript()
        (typescript / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        result = self.run_verify("typescript-snapshot", "--bundle", str(typescript))
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("five expected files", result.stderr)

    def test_typescript_bundle_accepts_signed_family(self) -> None:
        typescript = self.make_typescript()
        (typescript / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        result = self.run_verify(
            "typescript-bundle", "--bundle", str(typescript), "--tag", TAG, "--sha", SHA
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_typescript_bundle_rejects_wrong_source(self) -> None:
        typescript = self.make_typescript()
        (typescript / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        result = self.run_verify(
            "typescript-bundle", "--bundle", str(typescript), "--tag", TAG, "--sha", OTHER_SHA
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("source SHA does not match", result.stderr)

    def test_complete_bundle_combines_two_families(self) -> None:
        core = self.make_bundle()
        typescript = self.make_typescript()
        (typescript / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        result = self.run_verify(
            "bundle",
            "--bundle",
            str(core),
            "--typescript-family",
            str(typescript),
            "--tag",
            TAG,
            "--sha",
            SHA,
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_complete_uploaded_release_accepts_twelve_assets(self) -> None:
        core = self.make_bundle()
        typescript = self.make_typescript()
        (typescript / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        assets = self.combined_assets(core, typescript)
        self.set_responses(self.remote_responses(assets))
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(core),
            "--typescript-family",
            str(typescript),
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
        typescript = self.make_typescript()
        (typescript / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")
        assets = self.combined_assets(core, typescript)
        assets.append(asset("extra.tar.gz", "d" * 64))
        self.set_responses(self.remote_responses(assets))
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(core),
            "--typescript-family",
            str(typescript),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unexpected asset", result.stderr)

    def combined_assets(self, core: Path, typescript: Path) -> list[dict[str, object]]:
        digests = {**self.bundle_digests(core), **self.bundle_digests(typescript)}
        return [asset(name, digests[name]) for name in sorted(digests)]

    def remote_responses(self, assets: list[dict[str, object]]) -> dict[str, object]:
        return {
            f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
            f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
            f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [assets],
            f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
        }

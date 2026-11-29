"""Behavior tests for uploaded-release verification."""

from __future__ import annotations

from typing import cast

from test_release_support import (
    RELEASE_ID,
    REPO,
    SHA,
    TAG,
    ReleaseVerificationTest,
    asset,
    release,
)


class UploadedTests(ReleaseVerificationTest):
    def test_uploaded_bundle_matches_remote(self) -> None:
        bundle = self.make_bundle()
        self.set_responses(self.standard_responses(bundle))
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_uploaded_assets_paginate(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        self.assertIsInstance(assets, list)
        pages = cast(list[list[dict[str, object]]], assets)
        flat = pages[0]
        self.assertIsInstance(flat, list)
        responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"] = [
            flat[:2],
            flat[2:4],
            flat[4:],
        ]
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_uploaded_missing_asset(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        self.assertIsInstance(assets, list)
        pages = cast(list[list[dict[str, object]]], assets)
        flat = pages[0]
        self.assertIsInstance(flat, list)
        pages[0] = flat[:-1]
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing expected assets", result.stderr)

    def test_uploaded_extra_asset(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        self.assertIsInstance(assets, list)
        pages = cast(list[list[dict[str, object]]], assets)
        flat = pages[0]
        self.assertIsInstance(flat, list)
        flat.append(asset("extra.tar.gz", "0" * 64))
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unexpected asset", result.stderr)

    def test_uploaded_duplicate_asset(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        self.assertIsInstance(assets, list)
        pages = cast(list[list[dict[str, object]]], assets)
        flat = pages[0]
        self.assertIsInstance(flat, list)
        flat.append(flat[0])
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate asset", result.stderr)

    def test_uploaded_starter_asset(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        self.assertIsInstance(assets, list)
        pages = cast(list[list[dict[str, object]]], assets)
        flat = pages[0]
        self.assertIsInstance(flat, list)
        flat[0]["state"] = "starter"
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("not uploaded", result.stderr)

    def test_uploaded_null_digest(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        self.assertIsInstance(assets, list)
        pages = cast(list[list[dict[str, object]]], assets)
        flat = pages[0]
        self.assertIsInstance(flat, list)
        flat[0]["digest"] = None
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("no digest", result.stderr)

    def test_uploaded_digest_mismatch(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        assets = responses[f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"]
        self.assertIsInstance(assets, list)
        pages = cast(list[list[dict[str, object]]], assets)
        flat = pages[0]
        self.assertIsInstance(flat, list)
        flat[0]["digest"] = f"sha256:{'0' * 64}"
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("digest does not match", result.stderr)

    def test_uploaded_rejects_published_release(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        responses[f"repos/{REPO}/releases?per_page=100"] = [[release(RELEASE_ID, TAG, False, SHA)]]
        self.set_responses(responses)
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly one draft", result.stderr)
        self.assert_no_write_calls()

    def test_uploaded_missing_bundle(self) -> None:
        bundle = self.root / "missing-bundle"
        self.set_responses(self.standard_responses(self.make_bundle()))
        result = self.run_verify(
            "uploaded",
            "--bundle",
            str(bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("bundle is missing", result.stderr)

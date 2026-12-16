"""Behavior tests for published-release verification."""

from __future__ import annotations

import subprocess

from test_release_fixtures import RELEASE_ID, REPO, SHA, TAG
from test_release_support import ReleaseVerificationTest, release


class PublishedTests(ReleaseVerificationTest):
    def setUp(self) -> None:
        super().setUp()
        self.bundle = self.make_bundle()
        self.responses = self.standard_responses(self.bundle)
        self.responses[f"repos/{REPO}/releases?per_page=100"] = [
            [release(RELEASE_ID, TAG, False, SHA, immutable=True)]
        ]
        self.responses[f"repos/{REPO}/releases/{RELEASE_ID}"] = release(
            RELEASE_ID, TAG, False, SHA, immutable=True
        )

    def run_published(self) -> subprocess.CompletedProcess[str]:
        self.set_responses(self.responses)
        return self.run_verify(
            "published",
            "--bundle",
            str(self.bundle),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )

    def test_published_matches_remote(self) -> None:
        result = self.run_published()
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_published_rejects_draft(self) -> None:
        self.responses = self.standard_responses(self.bundle)
        result = self.run_published()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("draft release still exists", result.stderr)

    def test_published_requires_immutable_refreshed_release(self) -> None:
        states = (("false", False), ("missing", None), ("string", "true"), ("number", 1))
        for name, value in states:
            with self.subTest(state=name):
                refreshed = release(RELEASE_ID, TAG, False, SHA, immutable=True)
                if name == "missing":
                    del refreshed["immutable"]
                else:
                    refreshed["immutable"] = value
                self.responses[f"repos/{REPO}/releases/{RELEASE_ID}"] = refreshed
                result = self.run_published()
                self.assertNotEqual(result.returncode, 0)
                self.assertIn("published release is not immutable", result.stderr)

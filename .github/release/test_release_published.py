"""Behavior tests for published-release verification."""

from __future__ import annotations

from test_release_support import (
    RELEASE_ID,
    REPO,
    SHA,
    TAG,
    ReleaseVerificationTest,
    release,
)


class PublishedTests(ReleaseVerificationTest):
    def test_published_matches_remote(self) -> None:
        bundle = self.make_bundle()
        responses = self.standard_responses(bundle)
        responses[f"repos/{REPO}/releases?per_page=100"] = [
            [release(RELEASE_ID, TAG, False, SHA)]
        ]
        responses[f"repos/{REPO}/releases/{RELEASE_ID}"] = release(RELEASE_ID, TAG, False, SHA)
        self.set_responses(responses)
        result = self.run_verify(
            "published",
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

    def test_published_rejects_draft(self) -> None:
        bundle = self.make_bundle()
        self.set_responses(self.standard_responses(bundle))
        result = self.run_verify(
            "published",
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
        self.assertIn("draft release still exists", result.stderr)

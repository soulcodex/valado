"""Behavior tests for draft-release verification."""

from __future__ import annotations

from test_release_fixtures import OTHER_SHA, RELEASE_ID, REPO, SHA, TAG
from test_release_support import ReleaseVerificationTest, asset, release


class DraftTests(ReleaseVerificationTest):
    def test_empty_draft_is_resolved(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, f"{RELEASE_ID}\n")

    def test_annotated_tag_resolves_to_commit(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "tag", "sha": OTHER_SHA}},
                f"repos/{REPO}/git/tags/{OTHER_SHA}": {"object": {"type": "commit", "sha": SHA}},
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_missing_draft(self) -> None:
        self.set_responses({f"repos/{REPO}/releases?per_page=100": [[]]})
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly one draft", result.stderr)

    def test_multiple_drafts(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [
                    [release(RELEASE_ID, TAG, True, SHA), release(RELEASE_ID + 1, TAG, True, SHA)]
                ]
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("exactly one draft", result.stderr)

    def test_published_release_blocks_draft(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [
                    [release(RELEASE_ID, TAG, True, SHA), release(RELEASE_ID + 1, TAG, False, SHA)]
                ]
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("published release already exists", result.stderr)

    def test_partial_assets_block_draft(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [
                    [asset("partial.tar.gz", "0" * 64)]
                ],
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("no assets", result.stderr)

    def test_wrong_release_id(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA, "--release-id", "999")
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("release ID", result.stderr)

    def test_wrong_tag_commit(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {
                    "object": {"type": "commit", "sha": OTHER_SHA}
                },
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("does not resolve", result.stderr)

    def test_wrong_release_target_sha(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [
                    [release(RELEASE_ID, TAG, True, OTHER_SHA)]
                ],
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("target commit", result.stderr)

    def test_paginated_release_list(self) -> None:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [
                    [release(RELEASE_ID + 1, "v0.0.1", False, OTHER_SHA)],
                    [release(RELEASE_ID, TAG, True, SHA)],
                ],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [[]],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
            }
        )
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_no_mutating_calls_on_refusal(self) -> None:
        self.set_responses({f"repos/{REPO}/releases?per_page=100": [[]]})
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assert_no_write_calls()

    def test_select_only_returns_validated_draft_id(self) -> None:
        self.set_responses(self.standard_responses(self.make_bundle()))
        result = self.run_verify("draft", "--select-only", "--tag", TAG, "--sha", SHA)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, f"{RELEASE_ID}\n")

    def test_duplicate_tag_ref_is_rejected(self) -> None:
        self.set_responses(self.standard_responses(self.make_bundle()))
        self.tag_refs_override = f"{SHA}\trefs/tags/{TAG}\n{SHA}\trefs/tags/{TAG}\n"
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicated", result.stderr)

    def test_unexpected_tag_ref_is_rejected(self) -> None:
        self.set_responses(self.standard_responses(self.make_bundle()))
        self.tag_refs_override = f"{SHA}\trefs/tags/{TAG}\n{SHA}\trefs/tags/other\n"
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unexpected", result.stderr)

    def test_missing_tag_ref_is_rejected(self) -> None:
        self.set_responses(self.standard_responses(self.make_bundle()))
        self.tag_refs_override = ""
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("do not contain the exact tag", result.stderr)

    def test_commit_object_mismatch_is_rejected(self) -> None:
        self.set_responses(self.standard_responses(self.make_bundle()))
        self.commit_override = {"sha": OTHER_SHA, "commit": {}}
        result = self.run_verify("draft", "--tag", TAG, "--sha", SHA)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("commit object", result.stderr)

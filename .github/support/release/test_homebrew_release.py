"""Behavior tests for published-release supersession checks."""

from __future__ import annotations

import contextlib
import io
import json
import unittest
from typing import TypedDict

import homebrew_release
from test_release_support import temporary_root

TAG = "v0.1.0"
SHA = "a" * 40
OTHER_SHA = "b" * 40


class ReleaseFixture(TypedDict):
    id: int
    tag_name: str
    draft: bool
    prerelease: bool
    target_commitish: str


def release_record(
    release_id: int,
    tag: str,
    *,
    draft: bool = False,
    prerelease: bool = False,
    sha: str = SHA,
) -> ReleaseFixture:
    return {
        "id": release_id,
        "tag_name": tag,
        "draft": draft,
        "prerelease": prerelease,
        "target_commitish": sha,
    }


class HomebrewReleaseTests(unittest.TestCase):
    def setUp(self) -> None:
        self.releases_path = temporary_root(self) / "releases.json"

    def run_checker(
        self,
        releases: list[ReleaseFixture],
        *,
        tag: str = TAG,
        sha: str = SHA,
    ) -> tuple[int, str, str]:
        self.releases_path.write_text(json.dumps(releases), encoding="utf-8")
        stdout = io.StringIO()
        stderr = io.StringIO()
        with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
            return_code = homebrew_release.main(
                ["--tag", tag, "--sha", sha, "--releases", str(self.releases_path)]
            )
        return return_code, stdout.getvalue(), stderr.getvalue()

    def run_untrusted_checker(
        self,
        releases: object,
        *,
        tag: str = TAG,
        sha: str = SHA,
    ) -> tuple[int, str, str]:
        self.releases_path.write_text(json.dumps(releases), encoding="utf-8")
        stdout = io.StringIO()
        stderr = io.StringIO()
        with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
            return_code = homebrew_release.main(
                ["--tag", tag, "--sha", sha, "--releases", str(self.releases_path)]
            )
        return return_code, stdout.getvalue(), stderr.getvalue()

    def assert_failed(self, code: int, stderr: str, message: str) -> None:
        self.assertNotEqual(code, 0)
        self.assertIn(message, stderr)

    def test_candidate_is_latest_stable(self) -> None:
        code, stdout, stderr = self.run_checker([release_record(1, TAG)])
        self.assertEqual(code, 0, stderr)
        self.assertIn("latest published stable release is v0.1.0", stdout)

    def test_older_candidate_is_rejected(self) -> None:
        code, _, stderr = self.run_checker([release_record(2, "v0.2.0"), release_record(1, TAG)])
        self.assert_failed(code, stderr, "older than newer published stable release v0.2.0")

    def test_newer_draft_and_prerelease_do_not_supersede(self) -> None:
        code, _, stderr = self.run_checker(
            [
                release_record(1, TAG),
                release_record(2, "v0.2.0", draft=True),
                release_record(3, "v0.3.0-rc.1", prerelease=True),
            ]
        )
        self.assertEqual(code, 0, stderr)

    def test_candidate_must_be_published_stable(self) -> None:
        code, _, stderr = self.run_checker([release_record(1, TAG, draft=True)])
        self.assert_failed(code, stderr, "is not a published stable release")

    def test_candidate_target_must_match(self) -> None:
        code, _, stderr = self.run_checker([release_record(1, TAG, sha=OTHER_SHA)])
        self.assert_failed(code, stderr, "target commit does not match the released SHA")

    def test_candidate_target_must_be_a_commit_sha(self) -> None:
        code, _, stderr = self.run_checker([release_record(1, TAG, sha="main")])
        self.assert_failed(code, stderr, "target commit is not a Git object ID")

    def test_duplicate_stable_version_fails_closed(self) -> None:
        code, _, stderr = self.run_checker([release_record(1, TAG), release_record(2, TAG)])
        self.assert_failed(code, stderr, "duplicate published stable release version: 0.1.0")

    def test_malformed_release_fields_fail_closed(self) -> None:
        cases: tuple[tuple[object, str], ...] = (
            ([["not-an-object"]], "non-object entry"),
            (
                [{"id": 1, "tag_name": TAG, "draft": False, "target_commitish": SHA}],
                "boolean draft and prerelease",
            ),
            ([release_record(0, TAG)], "positive numeric ID"),
            ([release_record(1, "release-0.1.0")], "stable vX.Y.Z or prerelease"),
            ([release_record(1, "v0.2.0-rc.1")], "not marked prerelease"),
            ([release_record(1, TAG, prerelease=True)], "marked prerelease"),
        )
        for releases, message in cases:
            with self.subTest(message=message):
                code, _, stderr = self.run_untrusted_checker(releases)
                self.assert_failed(code, stderr, message)

    def test_noncanonical_tag_is_rejected(self) -> None:
        code, _, stderr = self.run_checker([release_record(1, TAG)], tag="0.1.0")
        self.assert_failed(code, stderr, "strict canonical vX.Y.Z tag")

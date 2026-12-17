#!/usr/bin/env python3
"""Validate release currency and captured Homebrew tap pull request state.

The tap job calls this for release supersession, pull request preflight and
admission, merge response checks, and terminal readback. It only reads captured
files and performs no provider calls.
"""

from __future__ import annotations

import argparse
import re
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import cast

import homebrew_pr
from homebrew_tap import TAG_PATTERN, VERSION_TEXT, canonical_version, version_key
from release_contract import SHA_PATTERN
from release_github import read_releases
from verification_support import VerificationError, fail

PRERELEASE_TAG_PATTERN = re.compile(rf"^v{VERSION_TEXT}-[0-9A-Za-z.-]+$")
MIN_RELEASE_ID = 1
MODES = ("release", "pr-preflight", "pr-resolve", "pr-admit", "merge-response", "readback")


class ReleaseArguments:
    mode: str
    tag: str
    sha: str
    releases: Path | None
    app_slug: str | None
    captures: Path | None
    candidate_tap: Path | None
    tap_main: Path | None
    expected_head: str | None
    merge_sha: str | None
    pr_number: int | None


@dataclass(frozen=True, slots=True)
class StableRelease:
    release_id: int
    tag: str
    version: str
    target: str


def release_fields(value: object) -> tuple[int, str, bool, bool, str]:
    if not isinstance(value, dict):
        fail("GitHub release list contains a non-object entry")
    release = cast(dict[object, object], value)
    release_id = release.get("id")
    if (
        not isinstance(release_id, int)
        or isinstance(release_id, bool)
        or release_id < MIN_RELEASE_ID
    ):
        fail("GitHub release list contains a release without a positive numeric ID")
    tag = release.get("tag_name")
    if not isinstance(tag, str) or not tag:
        fail("GitHub release list contains a release without a tag name")
    draft = release.get("draft")
    prerelease = release.get("prerelease")
    if not isinstance(draft, bool) or not isinstance(prerelease, bool):
        fail(f"release {tag!r} does not expose boolean draft and prerelease states")
    target = release.get("target_commitish")
    if not isinstance(target, str) or not target:
        fail(f"release {tag!r} does not expose a target commit")
    return release_id, tag, draft, prerelease, target


def add_stable_release(stable: dict[str, StableRelease], release: StableRelease) -> None:
    if release.version in stable:
        fail(f"duplicate published stable release version: {release.version}")
    stable[release.version] = release


def published_stable_releases(releases: list[object]) -> dict[str, StableRelease]:
    stable: dict[str, StableRelease] = {}
    for value in releases:
        release_id, tag, draft, prerelease, target = release_fields(value)
        stable_match = TAG_PATTERN.fullmatch(tag)
        prerelease_match = PRERELEASE_TAG_PATTERN.fullmatch(tag)
        if stable_match is not None:
            if prerelease:
                fail(f"stable release tag {tag!r} is marked prerelease")
            if not draft:
                add_stable_release(
                    stable,
                    StableRelease(
                        release_id=release_id,
                        tag=tag,
                        version=stable_match.group("version"),
                        target=target,
                    ),
                )
            continue
        if prerelease_match is not None:
            if not prerelease:
                fail(f"prerelease tag {tag!r} is not marked prerelease")
            continue
        fail(f"release tag is not a stable vX.Y.Z or prerelease vX.Y.Z-suffix: {tag!r}")
    return stable


def checked_latest_tag(releases: list[object], tag: str, sha: str) -> str:
    version = canonical_version(tag)
    stable = published_stable_releases(releases)
    candidate = stable.get(version)
    if candidate is None or candidate.tag != tag:
        fail(f"candidate {tag} is not a published stable release")
    if not SHA_PATTERN.fullmatch(candidate.target.lower()):
        fail(f"candidate {tag} target commit is not a Git object ID")
    if candidate.target.lower() != sha.lower():
        fail(f"candidate {tag} target commit does not match the released SHA")
    latest = max(stable.values(), key=lambda release: version_key(release.version))
    if version_key(version) < version_key(latest.version):
        fail(f"candidate {tag} is older than newer published stable release {latest.tag}")
    return latest.tag


def require_path(value: Path | None, option: str) -> Path:
    if value is None:
        fail(f"--{option} is required for this mode")
    return value


def require_text(value: str | None, option: str) -> str:
    if value is None or not value:
        fail(f"--{option} is required for this mode")
    return value


def require_number(value: int | None, option: str) -> int:
    if value is None or value < 1:
        fail(f"--{option} must be a positive integer")
    return value


def tap_expectation(args: ReleaseArguments) -> homebrew_pr.PullExpectation:
    slug = require_text(args.app_slug, "app-slug")
    return homebrew_pr.pull_expectation(args.tag, args.sha, slug)


def run_release(args: ReleaseArguments) -> str:
    releases = require_path(args.releases, "releases")
    latest = checked_latest_tag(read_releases(releases), args.tag, args.sha)
    return f"release {args.tag} is current. The latest published stable release is {latest}"


def run_preflight(args: ReleaseArguments, *, require_pull: bool) -> str:
    captures = require_path(args.captures, "captures")
    result = homebrew_pr.preflight(tap_expectation(args), captures)
    if require_pull and result == "create":
        fail("expected a matching release pull request for the release branch")
    return result


def run_admit(args: ReleaseArguments) -> str:
    releases = require_path(args.releases, "releases")
    checked_latest_tag(read_releases(releases), args.tag, args.sha)
    return homebrew_pr.admit(
        tap_expectation(args),
        require_path(args.captures, "captures"),
        require_path(args.candidate_tap, "candidate-tap"),
        require_path(args.tap_main, "tap-main"),
    )


def run_merge_response(args: ReleaseArguments) -> str:
    captures = require_path(args.captures, "captures")
    return f"merge-sha {homebrew_pr.validate_merge_response(captures)}"


def run_readback(args: ReleaseArguments) -> str:
    receipt = homebrew_pr.build_receipt(
        require_number(args.pr_number, "pr-number"),
        require_text(args.expected_head, "expected-head"),
        require_text(args.merge_sha, "merge-sha"),
    )
    return homebrew_pr.validate_readback(
        tap_expectation(args),
        require_path(args.captures, "captures"),
        require_path(args.candidate_tap, "candidate-tap"),
        receipt,
    )


def run_mode(args: ReleaseArguments) -> str:
    mode = args.mode
    if mode == "release":
        return run_release(args)
    if mode == "pr-preflight":
        return run_preflight(args, require_pull=False)
    if mode == "pr-resolve":
        return run_preflight(args, require_pull=True)
    if mode == "pr-admit":
        return run_admit(args)
    if mode == "merge-response":
        return run_merge_response(args)
    if mode == "readback":
        return run_readback(args)
    fail(f"unsupported mode: {mode!r}")


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mode", choices=MODES, default="release")
    parser.add_argument("--tag", required=True, help="strict canonical release tag vX.Y.Z")
    parser.add_argument("--sha", required=True, help="released lowercase Git commit ID")
    parser.add_argument("--releases", type=Path, help="captured release list")
    parser.add_argument("--app-slug", help="minted GitHub App slug")
    parser.add_argument("--captures", type=Path, help="captured tap pull request directory")
    parser.add_argument("--candidate-tap", type=Path, help="validated candidate formula checkout")
    parser.add_argument("--tap-main", type=Path, help="fresh tap main checkout")
    parser.add_argument("--expected-head", help="admitted pull request head SHA")
    parser.add_argument("--merge-sha", help="accepted squash commit SHA")
    parser.add_argument("--pr-number", type=int, help="admitted pull request number")
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv, namespace=ReleaseArguments())
    try:
        print(run_mode(args))
        return 0
    except VerificationError as error:
        print(f"homebrew_release.py: {error}", file=sys.stderr)
    except OSError as error:
        print(f"homebrew_release.py: required file failed: {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main())

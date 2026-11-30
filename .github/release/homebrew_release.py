#!/usr/bin/env python3
"""Reject a tap update when a newer stable release is already published.

The tap job calls this before rendering a formula and again immediately before
minting its write token. It only reads the paginated release list.
"""

from __future__ import annotations

import argparse
import os
import re
import sys
from dataclasses import dataclass
from typing import cast

from homebrew_tap import TAG_PATTERN, VERSION_TEXT, canonical_version, version_key
from release_contract import SHA_PATTERN, validate_repo
from release_github import list_releases
from verification_support import VerificationError, fail

REPOSITORY_ENV = "GITHUB_REPOSITORY"
PRERELEASE_TAG_PATTERN = re.compile(rf"^v{VERSION_TEXT}-[0-9A-Za-z.-]+$")
MIN_RELEASE_ID = 1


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


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tag", required=True, help="strict canonical release tag vX.Y.Z")
    parser.add_argument("--sha", required=True, help="released lowercase Git commit ID")
    parser.add_argument(
        "--repo", default=os.environ.get(REPOSITORY_ENV, ""), help="source owner/name"
    )
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    try:
        repo = validate_repo(args.repo)
        latest = checked_latest_tag(list_releases(repo), args.tag, args.sha)
        print(f"release {args.tag} is current; latest published stable release is {latest}")
        return 0
    except VerificationError as error:
        print(f"homebrew_release.py: {error}", file=sys.stderr)
    except OSError as error:
        print(f"homebrew_release.py: required command failed: {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main())

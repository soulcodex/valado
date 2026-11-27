"""Release tag, SHA, and repository input contracts."""

from __future__ import annotations

import re

from verification_support import fail

TAG_PATTERN = re.compile(r"^v(?P<version>[0-9]+\.[0-9]+\.[0-9]+)$")
SHA_PATTERN = re.compile(r"^[0-9a-f]{40,64}$")
REPO_PATTERN = re.compile(r"^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$")


def release_version(tag: str) -> str:
    match = TAG_PATTERN.fullmatch(tag)
    if not match:
        fail(f"release tag is not a strict vX.Y.Z tag: {tag!r}")
    return match.group("version")


def validate_tag_sha(tag: str, sha: str) -> None:
    release_version(tag)
    if sha != sha.lower() or not SHA_PATTERN.fullmatch(sha):
        fail(f"release SHA is not a full lowercase Git object ID: {sha!r}")


def validate_repo(repo: str) -> str:
    if not REPO_PATTERN.fullmatch(repo):
        fail(f"repository must be owner/name, got {repo!r}")
    return repo

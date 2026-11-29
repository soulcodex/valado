"""Read-only GitHub API and release state verification."""

from __future__ import annotations

import json
import re
from dataclasses import dataclass
from typing import Literal, TypeAlias, cast

from release_contract import SHA_PATTERN
from verification_support import fail, run_command

JsonObject: TypeAlias = dict[object, object]

ReleasePhase = Literal["draft", "uploaded", "published"]
DRAFT_PHASE: ReleasePhase = "draft"
UPLOADED_PHASE: ReleasePhase = "uploaded"
PUBLISHED_PHASE: ReleasePhase = "published"

GIT_OBJECT_COMMIT = "commit"
GIT_OBJECT_TAG = "tag"
ASSET_STATE_UPLOADED = "uploaded"
ASSET_DIGEST_PREFIX = "sha256:"
GITHUB_API_VERSION = "2022-11-28"
GITHUB_PAGE_SIZE = 100
MAX_ANNOTATED_TAG_DEPTH = 10
MIN_RELEASE_ID = 1

ASSET_DIGEST_PATTERN = re.compile(rf"^{re.escape(ASSET_DIGEST_PREFIX)}([0-9a-f]{{64}})$")


@dataclass(frozen=True, slots=True)
class ReleaseIdentity:
    """Expected remote release identity for one verification phase."""

    tag: str
    sha: str
    release_id: int | None


@dataclass(frozen=True, slots=True)
class PhasePolicy:
    """Release state and asset rules owned by one verification phase."""

    draft: bool
    requires_digests: bool


PHASE_POLICIES: dict[ReleasePhase, PhasePolicy] = {
    DRAFT_PHASE: PhasePolicy(draft=True, requires_digests=False),
    UPLOADED_PHASE: PhasePolicy(draft=True, requires_digests=True),
    PUBLISHED_PHASE: PhasePolicy(draft=False, requires_digests=True),
}


def gh_json(arguments: list[str]) -> object:
    process = run_command(
        ["gh", "api", "-H", f"X-GitHub-Api-Version: {GITHUB_API_VERSION}", *arguments],
        label="GitHub API read",
    )
    if not process.stdout.strip():
        fail("GitHub API read returned no JSON")
    try:
        return json.loads(process.stdout)
    except json.JSONDecodeError as error:
        fail(f"GitHub API returned invalid JSON: {error}")


def flatten_pages(value: object) -> list[object]:
    if not isinstance(value, list):
        fail("paginated GitHub response is not a JSON array")
    pages = cast(list[object], value)
    if not pages:
        return []
    if all(isinstance(item, list) for item in pages):
        flattened: list[object] = []
        for page in pages:
            flattened.extend(cast(list[object], page))
        return flattened
    if all(isinstance(item, dict) for item in pages):
        return list(pages)
    fail("paginated GitHub response has an unexpected shape")


def list_releases(repo: str) -> list[object]:
    return flatten_pages(
        gh_json(["--paginate", "--slurp", f"repos/{repo}/releases?per_page={GITHUB_PAGE_SIZE}"])
    )


def get_release(repo: str, release_id: int) -> JsonObject:
    value = gh_json([f"repos/{repo}/releases/{release_id}"])
    if not isinstance(value, dict):
        fail("GitHub release lookup did not return an object")
    return cast(JsonObject, value)


def list_assets(repo: str, release_id: int) -> list[object]:
    return flatten_pages(
        gh_json(
            [
                "--paginate",
                "--slurp",
                f"repos/{repo}/releases/{release_id}/assets?per_page={GITHUB_PAGE_SIZE}",
            ]
        )
    )


def get_git_object(repo: str, path: str, kind: str) -> JsonObject:
    value = gh_json([f"repos/{repo}/{path}"])
    if not isinstance(value, dict):
        fail(f"GitHub {kind} lookup did not return an object")
    return cast(JsonObject, value)


def verify_tag_commit(repo: str, tag: str, expected_sha: str) -> None:
    value = get_git_object(repo, f"git/ref/tags/{tag}", "tag ref")
    target = value.get("object")
    if not isinstance(target, dict):
        fail("tag ref does not contain an object")
    target_object = cast(JsonObject, target)
    for _ in range(MAX_ANNOTATED_TAG_DEPTH):
        object_type = target_object.get("type")
        object_sha = target_object.get("sha")
        if not isinstance(object_sha, str) or not SHA_PATTERN.fullmatch(object_sha.lower()):
            fail("tag resolution returned an invalid Git object ID")
        if object_type == GIT_OBJECT_COMMIT:
            if object_sha.lower() != expected_sha.lower():
                fail("release tag does not resolve to the released commit")
            return
        if object_type != GIT_OBJECT_TAG:
            fail(f"release tag resolves to an unsupported Git object type: {object_type!r}")
        value = get_git_object(repo, f"git/tags/{object_sha}", "tag object")
        target = value.get("object")
        if not isinstance(target, dict):
            fail("annotated tag does not contain an object")
        target_object = cast(JsonObject, target)
    fail("release tag object nesting is too deep")


def read_release_identity(release: JsonObject, tag: str, expected_sha: str) -> tuple[int, bool]:
    release_id = release.get("id")
    if not isinstance(release_id, int) or release_id < MIN_RELEASE_ID:
        fail("release does not have a positive numeric ID")
    if release.get("tag_name") != tag:
        fail("release tag does not match the expected tag")
    draft = release.get("draft")
    if not isinstance(draft, bool):
        fail("release does not expose a boolean draft state")
    target = release.get("target_commitish")
    if not isinstance(target, str) or target.lower() != expected_sha.lower():
        fail("release target commit does not match the expected SHA")
    return release_id, draft


def matching_releases(releases: list[object], tag: str, expected_sha: str) -> list[JsonObject]:
    matches: list[JsonObject] = []
    for release in releases:
        if not isinstance(release, dict):
            fail("GitHub release list contains a non-object entry")
        candidate = cast(JsonObject, release)
        if candidate.get("tag_name") != tag:
            continue
        read_release_identity(candidate, tag, expected_sha)
        matches.append(candidate)
    return matches


def phase_policy(phase: ReleasePhase) -> PhasePolicy:
    policy = PHASE_POLICIES.get(phase)
    if policy is None:
        fail(f"unsupported release phase: {phase}")
    return policy


def select_release(matches: list[JsonObject], policy: PhasePolicy) -> JsonObject:
    drafts = [release for release in matches if release.get("draft") is True]
    published = [release for release in matches if release.get("draft") is False]
    if policy.draft:
        if len(drafts) != 1:
            fail("expected exactly one draft release for the tag")
        if published:
            fail("a published release already exists for the tag")
        return drafts[0]
    if drafts:
        fail("a draft release still exists for the tag")
    if len(published) != 1:
        fail("expected exactly one published release for the tag")
    return published[0]


def verified_release_id(release: JsonObject, identity: ReleaseIdentity, policy: PhasePolicy) -> int:
    release_id, draft = read_release_identity(release, identity.tag, identity.sha)
    if identity.release_id is not None and release_id != identity.release_id:
        fail("release ID does not match the expected retained release ID")
    if draft != policy.draft:
        expected = "draft" if policy.draft else "published"
        fail(f"expected a {expected} release")
    return release_id


def recheck_release_identity(
    repo: str, release_id: int, identity: ReleaseIdentity, policy: PhasePolicy
) -> None:
    refreshed = get_release(repo, release_id)
    refreshed_id, refreshed_draft = read_release_identity(refreshed, identity.tag, identity.sha)
    if refreshed_id != release_id:
        fail("release identity changed during verification")
    if refreshed_draft != policy.draft:
        changed_to = "draft" if refreshed_draft else "published"
        fail(f"release identity changed to {changed_to} during verification")


def verify_release_assets(
    repo: str,
    release_id: int,
    policy: PhasePolicy,
    digests: dict[str, str] | None,
) -> None:
    assets = list_assets(repo, release_id)
    if not policy.requires_digests:
        if assets:
            fail("draft release must have no assets before upload")
        return
    if digests is None:
        fail("uploaded and published verification require the local bundle digests")
    verify_assets(assets, digests)


def verify_release_state(
    repo: str,
    identity: ReleaseIdentity,
    *,
    phase: ReleasePhase,
    digests: dict[str, str] | None,
) -> int:
    matches = matching_releases(list_releases(repo), identity.tag, identity.sha)
    policy = phase_policy(phase)
    selected = select_release(matches, policy)
    release_id = verified_release_id(selected, identity, policy)
    recheck_release_identity(repo, release_id, identity, policy)
    verify_release_assets(repo, release_id, policy, digests)
    verify_tag_commit(repo, identity.tag, identity.sha)
    return release_id


def verify_assets(assets: list[object], digests: dict[str, str]) -> None:
    expected_names = set(digests)
    seen: dict[str, str] = {}
    for asset in assets:
        if not isinstance(asset, dict):
            fail("release asset list contains a non-object entry")
        asset_object = cast(JsonObject, asset)
        name = asset_object.get("name")
        state = asset_object.get("state")
        digest = asset_object.get("digest")
        if not isinstance(name, str) or name not in expected_names:
            fail(f"release contains an unexpected asset: {name!r}")
        if name in seen:
            fail(f"release contains a duplicate asset: {name!r}")
        if state != ASSET_STATE_UPLOADED:
            fail(f"release asset is not uploaded: {name!r} state={state!r}")
        if not isinstance(digest, str):
            fail(f"release asset has no digest: {name!r}")
        match = ASSET_DIGEST_PATTERN.fullmatch(digest)
        if not match:
            fail(f"release asset does not have a SHA-256 digest: {name!r}")
        expected = f"{ASSET_DIGEST_PREFIX}{digests[name]}"
        if digest.lower() != expected:
            fail(f"release asset digest does not match the retained bundle: {name!r}")
        seen[name] = digest
    if set(seen) != expected_names:
        missing = sorted(expected_names - set(seen))
        fail(f"release is missing expected assets: {missing}")

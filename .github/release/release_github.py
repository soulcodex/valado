"""Read-only GitHub API and release state verification."""

from __future__ import annotations

import json
import re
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


def release_identity(release: JsonObject, tag: str, expected_sha: str) -> tuple[int, bool]:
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
        release_identity(candidate, tag, expected_sha)
        matches.append(candidate)
    return matches


def verify_release_state(
    repo: str,
    tag: str,
    sha: str,
    expected_release_id: int | None,
    *,
    phase: ReleasePhase,
    digests: dict[str, str] | None,
) -> int:
    releases = list_releases(repo)
    matches = matching_releases(releases, tag, sha)
    drafts = [release for release in matches if release.get("draft") is True]
    published = [release for release in matches if release.get("draft") is False]

    if phase == DRAFT_PHASE:
        if len(drafts) != 1:
            fail("expected exactly one draft release for the tag")
        if published:
            fail("a published release already exists for the tag")
    elif phase == UPLOADED_PHASE:
        if len(drafts) != 1:
            fail("expected exactly one draft release for the tag")
        if published:
            fail("a published release already exists for the tag")
    elif phase == PUBLISHED_PHASE:
        if drafts:
            fail("a draft release still exists for the tag")
        if len(published) != 1:
            fail("expected exactly one published release for the tag")
    else:
        fail(f"unsupported release phase: {phase}")

    selected = drafts[0] if phase in {DRAFT_PHASE, UPLOADED_PHASE} else published[0]
    selected_id, selected_draft = release_identity(selected, tag, sha)
    if expected_release_id is not None and selected_id != expected_release_id:
        fail("release ID does not match the expected retained release ID")
    if phase == PUBLISHED_PHASE and selected_draft:
        fail("expected a published release")
    if phase in {DRAFT_PHASE, UPLOADED_PHASE} and not selected_draft:
        fail("expected a draft release")

    refreshed = get_release(repo, selected_id)
    refreshed_id, refreshed_draft = release_identity(refreshed, tag, sha)
    if refreshed_id != selected_id:
        fail("release identity changed during verification")
    if phase == PUBLISHED_PHASE:
        if refreshed_draft:
            fail("release identity changed to draft during verification")
    elif not refreshed_draft:
        fail("release identity changed to published during verification")

    assets = list_assets(repo, selected_id)
    if phase == DRAFT_PHASE:
        if assets:
            fail("draft release must have no assets before upload")
    else:
        if digests is None:
            fail("uploaded and published verification require the local bundle digests")
        verify_assets(assets, digests)
    verify_tag_commit(repo, tag, sha)
    return selected_id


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

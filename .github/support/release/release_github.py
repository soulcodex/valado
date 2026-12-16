"""Read-only validation of captured GitHub release state."""

from __future__ import annotations

import re
from dataclasses import dataclass
from pathlib import Path
from typing import Literal, TypeAlias, cast

from release_contract import SHA_PATTERN
from verification_support import fail, load_json_object, load_json_value

JsonObject: TypeAlias = dict[object, object]

ReleasePhase = Literal["draft", "uploaded", "published"]
DRAFT_PHASE: ReleasePhase = "draft"
UPLOADED_PHASE: ReleasePhase = "uploaded"
PUBLISHED_PHASE: ReleasePhase = "published"

ASSET_STATE_UPLOADED = "uploaded"
ASSET_DIGEST_PREFIX = "sha256:"
MIN_RELEASE_ID = 1
TAG_REF_FIELD_COUNT = 2

RELEASES_CAPTURE = "releases.json"
RELEASE_CAPTURE = "release.json"
ASSETS_CAPTURE = "assets.json"
TAG_REFS_CAPTURE = "tag-refs.txt"
COMMIT_CAPTURE = "commit.json"

ASSET_DIGEST_PATTERN = re.compile(rf"^{re.escape(ASSET_DIGEST_PREFIX)}([0-9a-f]{{64}})$")


@dataclass(frozen=True, slots=True)
class ReleaseIdentity:
    """Expected remote release identity for one verification phase."""

    tag: str
    sha: str
    release_id: int | None


@dataclass(frozen=True, slots=True)
class ReleaseCapture:
    """Visible producer captures consumed by one release verification phase."""

    releases: Path
    release: Path
    assets: Path
    tag_refs: Path
    commit: Path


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


def release_capture(directory: Path) -> ReleaseCapture:
    if not directory.is_dir():
        fail(f"release capture directory is unavailable: {directory}")
    return ReleaseCapture(
        releases=directory / RELEASES_CAPTURE,
        release=directory / RELEASE_CAPTURE,
        assets=directory / ASSETS_CAPTURE,
        tag_refs=directory / TAG_REFS_CAPTURE,
        commit=directory / COMMIT_CAPTURE,
    )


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


def read_releases(path: Path) -> list[object]:
    return flatten_pages(load_json_value(path, "captured release list"))


def read_release(path: Path) -> JsonObject:
    return cast(JsonObject, load_json_object(path, "captured release"))


def read_assets(path: Path) -> list[object]:
    return flatten_pages(load_json_value(path, "captured release asset list"))


def verify_tag_refs(path: Path, tag: str, expected_sha: str) -> None:
    try:
        text = path.read_text(encoding="ascii")
    except (OSError, UnicodeDecodeError) as error:
        fail(f"captured tag refs are unavailable or not ASCII: {error}")
    base_ref = f"refs/tags/{tag}"
    peeled_ref = f"{base_ref}^{{}}"
    expected_refs = {base_ref, peeled_ref}
    seen: dict[str, str] = {}
    for line in text.splitlines():
        parts = line.split("\t")
        if len(parts) != TAG_REF_FIELD_COUNT:
            fail(f"captured tag ref line is malformed: {line!r}")
        sha, ref = parts
        if sha != sha.lower() or SHA_PATTERN.fullmatch(sha) is None:
            fail(f"captured tag ref has an invalid object ID: {sha!r}")
        if ref not in expected_refs:
            fail(f"captured tag ref is unexpected: {ref!r}")
        if ref in seen:
            fail(f"captured tag ref is duplicated: {ref!r}")
        seen[ref] = sha
    if base_ref not in seen:
        fail("captured tag refs do not contain the exact tag")
    peeled = seen.get(peeled_ref)
    effective = peeled if peeled is not None else seen[base_ref]
    if effective != expected_sha.lower():
        fail("captured tag does not resolve to the released commit")


def verify_commit_object(path: Path, expected_sha: str) -> None:
    document = load_json_object(path, "captured commit object")
    sha = document.get("sha")
    commit = document.get("commit")
    if not isinstance(sha, str) or sha != sha.lower() or SHA_PATTERN.fullmatch(sha) is None:
        fail("captured commit object has an invalid SHA")
    if sha != expected_sha.lower():
        fail("captured commit object does not match the retained SHA")
    if not isinstance(commit, dict):
        fail("captured commit response is not a commit object")


def verify_tag_binding(capture: ReleaseCapture, tag: str, expected_sha: str) -> None:
    verify_tag_refs(capture.tag_refs, tag, expected_sha)
    verify_commit_object(capture.commit, expected_sha)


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


def verify_refreshed_release(
    release: JsonObject, release_id: int, identity: ReleaseIdentity, policy: PhasePolicy
) -> None:
    refreshed_id, refreshed_draft = read_release_identity(release, identity.tag, identity.sha)
    if refreshed_id != release_id:
        fail("release identity changed during verification")
    if refreshed_draft != policy.draft:
        changed_to = "draft" if refreshed_draft else "published"
        fail(f"release identity changed to {changed_to} during verification")
    if not policy.draft and release.get("immutable") is not True:
        fail("published release is not immutable")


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


def verify_release_assets(
    capture: ReleaseCapture,
    policy: PhasePolicy,
    digests: dict[str, str] | None,
) -> None:
    assets = read_assets(capture.assets)
    if not policy.requires_digests:
        if assets:
            fail("draft release must have no assets before upload")
        return
    if digests is None:
        fail("uploaded and published verification require the local bundle digests")
    verify_assets(assets, digests)


def select_draft_release(capture: ReleaseCapture, tag: str, sha: str) -> int:
    verify_tag_binding(capture, tag, sha)
    matches = matching_releases(read_releases(capture.releases), tag, sha)
    policy = phase_policy(DRAFT_PHASE)
    selected = select_release(matches, policy)
    return verified_release_id(selected, ReleaseIdentity(tag, sha, None), policy)


def verify_release_state(
    capture: ReleaseCapture,
    identity: ReleaseIdentity,
    *,
    phase: ReleasePhase,
    digests: dict[str, str] | None,
) -> int:
    verify_tag_binding(capture, identity.tag, identity.sha)
    matches = matching_releases(read_releases(capture.releases), identity.tag, identity.sha)
    policy = phase_policy(phase)
    selected = select_release(matches, policy)
    release_id = verified_release_id(selected, identity, policy)
    refreshed = read_release(capture.release)
    verify_refreshed_release(refreshed, release_id, identity, policy)
    verify_release_assets(capture, policy, digests)
    return release_id

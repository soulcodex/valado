"""Validate captured Homebrew tap pull request state without provider calls."""

from __future__ import annotations

import re
from dataclasses import dataclass
from pathlib import Path
from typing import TypeAlias, cast

from homebrew_tap import (
    FORMULA_NAMES,
    canonical_version,
    formula_action,
    formula_path,
    read_existing,
)
from release_contract import SHA_PATTERN
from release_github import JsonObject, flatten_pages
from verification_support import fail, load_json_object, load_json_value

TAP_REPOSITORY = "soulcodex/homebrew-tap"
ALLOWED_PATHS = frozenset(formula_path(name).as_posix() for name in FORMULA_NAMES)
AUDIT_BODY_LINE_COUNT = 3
BRANCH_REF_FIELD_COUNT = 2
APP_SLUG_PATTERN = re.compile(r"^[A-Za-z0-9][A-Za-z0-9-]*$")
RUN_URL_PATTERN = re.compile(r"^https://github\.com/soulcodex/valado/actions/runs/[1-9][0-9]*$")


@dataclass(frozen=True, slots=True)
class PullExpectation:
    tag: str
    sha: str
    branch: str
    title: str
    author: str


@dataclass(frozen=True, slots=True)
class PullRequest:
    number: int
    state: str
    merged: bool
    head_sha: str
    changed_files: int | None


MergeReceipt: TypeAlias = tuple[int, str, str]


def pull_expectation(tag: str, sha: str, app_slug: str) -> PullExpectation:
    version = canonical_version(tag)
    require_sha(sha, "release SHA")
    if not APP_SLUG_PATTERN.fullmatch(app_slug):
        fail(f"GitHub App slug is not valid: {app_slug!r}")
    return PullExpectation(
        tag, sha, f"valado-release-{tag}", f"valado {version}", f"{app_slug}[bot]"
    )


def build_receipt(number: int, head_sha: str, merge_sha: str) -> MergeReceipt:
    if number < 1:
        fail("admitted pull request number must be positive")
    return (
        number,
        require_sha(head_sha, "admitted pull request head"),
        require_sha(merge_sha, "accepted squash commit"),
    )


def require_object(value: object, description: str) -> JsonObject:
    if not isinstance(value, dict):
        fail(f"{description} must be a JSON object")
    return cast(JsonObject, value)


def require_string(obj: JsonObject, key: str, description: str) -> str:
    value = obj.get(key)
    if not isinstance(value, str) or not value:
        fail(f"{description} has no {key}")
    return value


def require_count(obj: JsonObject, key: str, description: str) -> int:
    value = obj.get(key)
    if not isinstance(value, int) or isinstance(value, bool) or value < 1:
        fail(f"{description} has no positive integer {key}")
    return value


def require_sha(value: object, description: str) -> str:
    if not isinstance(value, str) or value != value.lower() or not SHA_PATTERN.fullmatch(value):
        fail(f"{description} is not a full lowercase Git object ID")
    return value


def require_side(pull: JsonObject, side: str) -> JsonObject:
    side_value = require_object(pull.get(side), f"pull request {side}")
    repo = require_object(side_value.get("repo"), f"pull request {side} repository")
    if require_string(repo, "full_name", f"pull request {side} repository") != TAP_REPOSITORY:
        fail(f"pull request {side} repository is not {TAP_REPOSITORY}")
    return side_value


def validate_body(value: object, expectation: PullExpectation) -> None:
    if not isinstance(value, str):
        fail("pull request body is not a string")
    lines = value.splitlines()
    if len(lines) != AUDIT_BODY_LINE_COUNT:
        fail("pull request body must contain release, source, and run audit lines")
    if lines[0] != f"Release: {expectation.tag}":
        fail("pull request body does not match the release tag")
    if lines[1] != f"Source: {expectation.sha}":
        fail("pull request body does not match the released source commit")
    run_url = lines[2].removeprefix("Run: ")
    if lines[2] == run_url or not RUN_URL_PATTERN.fullmatch(run_url):
        fail("pull request body does not contain a canonical Valado run URL")


def validate_identity(pull: JsonObject, expectation: PullExpectation) -> str:
    head = require_side(pull, "head")
    base = require_side(pull, "base")
    if require_string(base, "ref", "pull request base") != "main":
        fail("pull request base ref is not main")
    if require_string(head, "ref", "pull request head") != expectation.branch:
        fail("pull request head ref does not match the release branch")
    user = require_object(pull.get("user"), "pull request author")
    if require_string(user, "login", "pull request author") != expectation.author:
        fail("pull request author does not match the expected App bot")
    if require_string(pull, "title", "pull request") != expectation.title:
        fail("pull request title does not match the release")
    validate_body(pull.get("body"), expectation)
    if pull.get("draft") is not False:
        fail("pull request must not be a draft")
    return require_sha(head.get("sha"), "pull request head")


def parse_state(pull: JsonObject, *, detail: bool) -> tuple[str, bool]:
    state = require_string(pull, "state", "pull request")
    if state not in ("open", "closed"):
        fail(f"pull request state is not open or closed: {state!r}")
    merged_at = pull.get("merged_at")
    if merged_at is not None and (not isinstance(merged_at, str) or not merged_at):
        fail("pull request merged_at is not a timestamp or null")
    merged = merged_at is not None
    if state == "open" and merged:
        fail("open pull request exposes a merged timestamp")
    if detail and pull.get("merged") is not merged:
        fail("pull request detail does not expose a consistent boolean merged state")
    return state, merged


def parse_pull(value: object, expectation: PullExpectation, *, detail: bool) -> PullRequest:
    pull = require_object(value, "captured pull request")
    number = require_count(pull, "number", "pull request")
    state, merged = parse_state(pull, detail=detail)
    changed = require_count(pull, "changed_files", "pull request detail") if detail else None
    return PullRequest(number, state, merged, validate_identity(pull, expectation), changed)


def read_capture_text(path: Path, description: str) -> str:
    try:
        return path.read_text(encoding="ascii")
    except (OSError, UnicodeDecodeError) as error:
        fail(f"{description} is unavailable or not ASCII: {error}")


def read_capture_bytes(path: Path, description: str) -> bytes:
    try:
        return path.read_bytes()
    except OSError as error:
        fail(f"{description} is unavailable: {error}")


def read_branch_ref(path: Path, branch: str) -> str | None:
    expected_ref = f"refs/heads/{branch}"
    seen: str | None = None
    for line in read_capture_text(path, "captured release branch refs").splitlines():
        parts = line.split("\t")
        if len(parts) != BRANCH_REF_FIELD_COUNT:
            fail(f"captured release branch ref line is malformed: {line!r}")
        sha, ref = parts
        if ref != expected_ref:
            fail(f"captured release branch ref is unexpected: {ref!r}")
        require_sha(sha, "captured release branch ref")
        if seen is not None:
            fail("captured release branch ref is duplicated")
        seen = sha
    return seen


def validate_pull_files(path: Path) -> set[str]:
    entries = flatten_pages(load_json_value(path, "captured pull request file list"))
    if not entries:
        fail("pull request changes no files")
    seen: set[str] = set()
    for value in entries:
        entry = require_object(value, "pull request file entry")
        filename = require_string(entry, "filename", "pull request file entry")
        status = require_string(entry, "status", "pull request file entry")
        if filename not in ALLOWED_PATHS or status not in {"added", "modified"}:
            fail(f"pull request changes unexpected path: {filename!r} {status!r}")
        if entry.get("previous_filename") is not None or filename in seen:
            fail(f"pull request renames or duplicates path: {filename!r}")
        seen.add(filename)
    return seen


def expected_formulas(candidate_tap: Path) -> dict[str, bytes]:
    formulas: dict[str, bytes] = {}
    for formula in FORMULA_NAMES:
        data = read_existing(candidate_tap / formula_path(formula))
        if data is None:
            fail(f"validated candidate formula is missing: {formula}")
        formulas[formula] = data
    return formulas


def validate_captured_formulas(captures: Path, prefix: str, expected: dict[str, bytes]) -> None:
    for formula in FORMULA_NAMES:
        path = captures / f"{prefix}-{formula}.rb"
        data = read_capture_bytes(path, f"captured {formula} formula bytes")
        if data != expected[formula]:
            fail(f"captured {formula} formula bytes do not match the validated render")


def validate_branch_position(branch_head: str | None, pull: PullRequest) -> None:
    if pull.state == "closed" and not pull.merged:
        fail("release pull request is closed without being merged")
    if pull.state == "open" and branch_head != pull.head_sha:
        fail("release branch head does not match the pull request head")
    if pull.merged and branch_head is not None and branch_head != pull.head_sha:
        fail("merged release branch points to an unexpected commit")


def creation_number(captures: Path) -> int:
    created = cast(JsonObject, load_json_object(captures / "create.json", "creation response"))
    return require_count(created, "number", "pull request creation response")


def preflight(expectation: PullExpectation, captures: Path) -> str:
    pulls = flatten_pages(load_json_value(captures / "pulls.json", "pull request list"))
    branch_head = read_branch_ref(captures / "branch-refs.txt", expectation.branch)
    if len(pulls) > 1:
        fail("more than one pull request exists for the release branch")
    if not pulls:
        if branch_head is not None:
            fail("release branch exists without a matching pull request")
        return "create"
    pull = parse_pull(pulls[0], expectation, detail=False)
    validate_branch_position(branch_head, pull)
    return f"inspect {pull.number}"


def formula_actions(tap_main: Path, expected: dict[str, bytes], version: str) -> dict[str, str]:
    actions: dict[str, str] = {}
    for formula in FORMULA_NAMES:
        path = tap_main / formula_path(formula)
        actions[formula] = formula_action(path, formula, version, expected[formula])
    return actions


def admit(expectation: PullExpectation, captures: Path, candidate_tap: Path, tap_main: Path) -> str:
    detail = load_json_object(captures / "pr.json", "captured pull request detail")
    pull = parse_pull(detail, expectation, detail=True)
    branch = expectation.branch
    validate_branch_position(read_branch_ref(captures / "branch-refs.txt", branch), pull)
    files = validate_pull_files(captures / "pr-files.json")
    if pull.changed_files != len(files):
        fail("pull request changed_files does not match the captured file list")
    expected = expected_formulas(candidate_tap)
    validate_captured_formulas(captures, "pr-formula", expected)
    main_sha = read_capture_text(captures / "main-sha.txt", "captured tap main SHA").strip()
    require_sha(main_sha, "tap main SHA")
    actions = formula_actions(tap_main, expected, canonical_version(expectation.tag))
    if pull.merged:
        if any(action != "unchanged" for action in actions.values()):
            fail("merged release pull request does not match current tap formulas")
        return f"noop {pull.number} {pull.head_sha}"
    return f"merge {pull.number} {pull.head_sha}"


def validate_merge_response(captures: Path) -> str:
    response = load_json_object(captures / "merge.json", "captured pull request merge response")
    if response.get("merged") is not True:
        fail(f"pull request merge was not accepted: {response.get('message')!r}")
    return require_sha(response.get("sha"), "merge response squash commit")


def validate_readback(
    expectation: PullExpectation, captures: Path, candidate_tap: Path, receipt: MergeReceipt
) -> str:
    number, head_sha, merge_sha = receipt
    detail = load_json_object(captures / "readback-pr.json", "captured merged pull request")
    pull = parse_pull(detail, expectation, detail=True)
    if pull.number != number or pull.state != "closed" or not pull.merged:
        fail("merged pull request readback does not match the admitted pull request")
    if pull.head_sha != head_sha or detail.get("merge_commit_sha") != merge_sha:
        fail("merged pull request does not identify the admitted head and squash commit")
    validate_captured_formulas(captures, "squash-formula", expected_formulas(candidate_tap))
    return f"merged {pull.number} {merge_sha} {pull.head_sha}"

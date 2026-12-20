"""GuardResult wire validation and Action output publication."""

from __future__ import annotations

import json
import re
from dataclasses import dataclass
from pathlib import Path
from typing import Mapping, NoReturn, cast

GUARD_API_VERSION = "valado.soulcodex.link/v1alpha1"
GUARD_KIND = "GuardResult"
GUARD_RESULT_STATES = frozenset({"pass"})
CLASSIFICATIONS = frozenset(
    {"implementation", "policy-proposal", "control-change", "mixed-change", "unknown"}
)
TS_ADAPTER = "typescript/v1"
TS_PROTOCOL = "valado-typescript-facts/v1"
TS_PROFILE = "oxc-static"
TS_COLLECTOR = "valado-typescript-collector"
HEX_64 = re.compile(r"^[0-9a-f]{64}$")
TS_STABLE_KEYS = (
    "adapter",
    "protocol",
    "profile",
    "projects",
    "buildId",
    "lockSha256",
    "target",
    "executableSha256",
)
TS_DIGESTS = ("configuration", "requiredSource", "resolutionInput")


class GuardDriverError(Exception):
    pass


@dataclass(frozen=True)
class NativeContext:
    go_version: str
    goos: str
    goarch: str
    cgo: bool


@dataclass(frozen=True)
class TypeScriptExpected:
    projects: tuple[str, ...]
    build_id: str


@dataclass(frozen=True)
class GuardEnvelope:
    classification: str
    technical_ready: bool
    proposal_reviewable: bool
    review_required: bool


def fail(message: str) -> NoReturn:
    raise GuardDriverError(message)


def object_at(value: object, label: str) -> dict[str, object]:
    if not isinstance(value, dict):
        fail(f"{label} is missing or not an object")
    return cast(dict[str, object], value)


def string_at(value: object, label: str, key: str) -> str:
    entry = object_at(value, label).get(key)
    if not isinstance(entry, str):
        fail(f"{label}.{key} is missing or not a string")
    return entry


def verify_revision(value: object, oid: str, label: str) -> None:
    revision = object_at(value, f"guard {label}")
    if revision.get("kind") != "commit":
        fail(f"guard {label} is not a commit")
    if revision.get("oid") != oid:
        fail(f"guard {label} does not match the bound revision")


def verify_context_value(value: object, expected: NativeContext, label: str) -> None:
    entry = object_at(value, f"guard {label} context")
    if entry.get("goVersion") != expected.go_version:
        fail(f"guard {label} goVersion does not match the Action input")
    if entry.get("goos") != expected.goos:
        fail(f"guard {label} goos does not match the Action input")
    if entry.get("goarch") != expected.goarch:
        fail(f"guard {label} goarch does not match the Action input")
    cgo = entry.get("cgo")
    if not isinstance(cgo, bool) or cgo is not expected.cgo:
        fail(f"guard {label} cgo does not match the Action input")


def verify_context(value: object, expected: NativeContext | TypeScriptExpected) -> None:
    context = object_at(value, "guard context")
    if context.get("verified") is not True:
        fail("guard context is not verified")
    if isinstance(expected, NativeContext):
        verify_context_value(context.get("expected"), expected, "expected")
        verify_context_value(context.get("observed"), expected, "observed")
    else:
        verify_type_script_context(context, expected)


def verify_type_script_context(context: Mapping[str, object], expected: TypeScriptExpected) -> None:
    expected_value = object_at(context.get("expected"), "guard expected context")
    if (
        expected_value.get("adapter") != TS_ADAPTER
        or expected_value.get("protocol") != TS_PROTOCOL
        or expected_value.get("profile") != TS_PROFILE
        or expected_value.get("buildId") != expected.build_id
    ):
        fail("guard expected TypeScript identity does not match the Action inputs")
    if expected_value.get("projects") != list(expected.projects):
        fail("guard expected projects do not match the Action inputs")
    for key in TS_STABLE_KEYS[4:]:
        value = expected_value.get(key)
        if not isinstance(value, str) or value == "":
            fail(f"guard expected TypeScript {key} is missing")
    observed = object_at(context.get("observed"), "guard observed context")
    for key in TS_STABLE_KEYS:
        if observed.get(key) != expected_value.get(key):
            fail(f"guard observed TypeScript {key} does not match the expected compatibility")
    for snapshot in ("baseline", "candidate"):
        entry = object_at(observed.get(snapshot), f"guard observed {snapshot}")
        for digest in TS_DIGESTS:
            value = entry.get(digest)
            if not isinstance(value, str) or HEX_64.fullmatch(value) is None:
                fail(f"guard observed {snapshot} digest is invalid")


def verify_result_header(result: Mapping[str, object]) -> tuple[str, bool, bool, bool]:
    if result.get("apiVersion") != GUARD_API_VERSION:
        fail("guard result apiVersion is not recognized")
    if result.get("kind") != GUARD_KIND:
        fail("guard result kind is not recognized")
    result_state = result.get("result")
    if not isinstance(result_state, str) or result_state not in GUARD_RESULT_STATES:
        fail("guard result is not pass")
    technical_ready = result.get("technicalReady")
    if not isinstance(technical_ready, bool) or not technical_ready:
        fail("guard result is not technically ready")
    classification = result.get("classification")
    if not isinstance(classification, str) or classification not in CLASSIFICATIONS:
        fail("guard result classification is not recognized")
    proposal_reviewable = result.get("proposalReviewable")
    if not isinstance(proposal_reviewable, bool):
        fail("guard result proposalReviewable is not a boolean")
    review_required = result.get("reviewRequired")
    if not isinstance(review_required, bool):
        fail("guard result reviewRequired is not a boolean")
    return classification, technical_ready, proposal_reviewable, review_required


def decode_guard_result(
    raw: bytes, base: str, candidate: str, expected: NativeContext | TypeScriptExpected
) -> GuardEnvelope:
    try:
        document = json.loads(raw)
    except (UnicodeDecodeError, json.JSONDecodeError) as error:
        raise GuardDriverError("guard result is not valid JSON") from error
    result = object_at(document, "guard result")
    classification, ready, reviewable, review_required = verify_result_header(result)
    verify_revision(result.get("base"), base, "base")
    verify_revision(result.get("candidate"), candidate, "candidate")
    verify_context(result.get("context"), expected)
    return GuardEnvelope(classification, ready, reviewable, review_required)


def publish(outputs: str | None, envelope: GuardEnvelope, result_path: Path) -> None:
    if outputs is None:
        fail("GITHUB_OUTPUT is not set")
    output_path = Path(outputs)
    if not output_path.is_absolute():
        fail("GITHUB_OUTPUT must be an absolute file")
    if not result_path.is_absolute() or not result_path.is_file():
        fail("guard result file is not an available absolute file")
    values = {
        "classification": envelope.classification,
        "technical-ready": "true" if envelope.technical_ready else "false",
        "proposal-reviewable": "true" if envelope.proposal_reviewable else "false",
        "review-required": "true" if envelope.review_required else "false",
        "result-path": str(result_path),
    }
    for value in values.values():
        if "\n" in value or "\r" in value:
            fail("Action output value contains a line break")
    content = "".join(f"{name}={value}\n" for name, value in values.items())
    try:
        with output_path.open("a", encoding="utf-8") as handle:
            handle.write(content)
    except OSError as error:
        raise GuardDriverError("cannot publish Action outputs") from error

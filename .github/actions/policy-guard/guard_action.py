"""Trusted Action input, event, runner and work-directory binding."""

from __future__ import annotations

import json
import re
import tempfile
import unicodedata
from dataclasses import dataclass
from pathlib import Path
from typing import Mapping

from guard_result import (
    GuardDriverError,
    NativeContext,
    TypeScriptExpected,
    fail,
    object_at,
    string_at,
)

STABLE_CLI_VERSION = re.compile(r"^v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)$")
PULL_MERGE_REF = re.compile(r"^refs/pull/[1-9][0-9]*/merge$")
ACTION_ROOT_PARENT_INDEX = 2
DEFAULT_TYPESCRIPT_PROJECT = "tsconfig.json"


@dataclass(frozen=True)
class ActionInputs:
    cli_version: str
    base: str
    candidate: str
    head: str
    adapter: str
    projects: tuple[str, ...]
    go_version: str
    goos: str
    goarch: str
    cgo: str
    config: str
    controls: tuple[str, ...]

    def expected_context(self) -> NativeContext | TypeScriptExpected:
        if self.adapter == "go":
            return NativeContext(self.go_version, self.goos, self.goarch, self.cgo == "1")
        selected = self.projects or (DEFAULT_TYPESCRIPT_PROJECT,)
        return TypeScriptExpected(normalized_projects(selected))


@dataclass(frozen=True)
class EventBinding:
    workspace: Path
    action_root: Path
    inputs: ActionInputs


@dataclass(frozen=True)
class WorkDirectory:
    root: Path
    temp: Path
    home: Path


def require_value(environment: Mapping[str, str], key: str) -> str:
    value = environment.get(key)
    if value is None:
        fail(f"required environment value is missing: {key}")
    return value


def parse_lines(value: str, label: str) -> tuple[str, ...]:
    if value == "":
        return ()
    entries = value.split("\n")
    if entries[-1] == "":
        entries.pop()
    if any(entry == "" for entry in entries):
        fail(f"{label} contains an empty entry")
    return tuple(entries)


def normalized_projects(projects: tuple[str, ...]) -> tuple[str, ...]:
    normalized = tuple(sorted(unicodedata.normalize("NFC", project) for project in projects))
    if len(set(normalized)) != len(normalized):
        fail("projects contains duplicate normalized entries")
    return normalized


def read_inputs(environment: Mapping[str, str]) -> ActionInputs:
    cli_version = require_value(environment, "VALADO_CLI_VERSION")
    if STABLE_CLI_VERSION.fullmatch(cli_version) is None:
        fail("cli-version must be an exact stable vX.Y.Z release")
    adapter = environment.get("VALADO_ADAPTER", "go")
    if adapter not in {"go", "typescript"}:
        fail("adapter must be go or typescript")
    projects = parse_lines(environment.get("VALADO_PROJECTS", ""), "projects")
    go_values = {
        "go-version": environment.get("VALADO_GO_VERSION", ""),
        "goos": environment.get("VALADO_GOOS", ""),
        "goarch": environment.get("VALADO_GOARCH", ""),
        "cgo": environment.get("VALADO_CGO", ""),
    }
    if adapter == "go":
        if projects:
            fail("projects require the typescript adapter")
        missing = [name for name, value in go_values.items() if value == ""]
        if missing:
            fail(f"missing Go-only input: {missing[0]}")
        if go_values["cgo"] not in {"0", "1"}:
            fail("cgo must be 0 or 1")
    elif any(go_values.values()):
        fail("Go-only inputs must be empty in TypeScript mode")
    return ActionInputs(
        cli_version=cli_version,
        base=require_value(environment, "VALADO_BASE"),
        candidate=require_value(environment, "VALADO_CANDIDATE"),
        head=require_value(environment, "VALADO_HEAD"),
        adapter=adapter,
        projects=projects,
        go_version=go_values["go-version"],
        goos=go_values["goos"],
        goarch=go_values["goarch"],
        cgo=go_values["cgo"],
        config=environment.get("VALADO_CONFIG", "valado.yaml"),
        controls=parse_lines(environment.get("VALADO_CONTROLS", ""), "controls"),
    )


def validate_runner(environment: Mapping[str, str]) -> None:
    if require_value(environment, "RUNNER_OS") != "Linux":
        fail("supported runner OS is Linux")
    if require_value(environment, "RUNNER_ARCH") != "X64":
        fail("supported runner architecture is X64")
    if require_value(environment, "RUNNER_ENVIRONMENT") != "github-hosted":
        fail("supported runner environment is github-hosted")


def absolute_directory(value: str, label: str) -> Path:
    path = Path(value)
    if not path.is_absolute() or not path.is_dir():
        fail(f"{label} must be an absolute directory")
    return path


def absolute_file(value: str, label: str) -> Path:
    path = Path(value)
    if not path.is_absolute() or not path.is_file():
        fail(f"{label} must be an absolute file")
    return path


def read_event(path: Path) -> dict[str, object]:
    try:
        raw = path.read_bytes()
    except OSError as error:
        raise GuardDriverError("cannot read the event payload") from error
    try:
        document = json.loads(raw)
    except (UnicodeDecodeError, json.JSONDecodeError) as error:
        raise GuardDriverError("event payload is not valid JSON") from error
    return object_at(document, "event payload")


def bind_event(environment: Mapping[str, str], inputs: ActionInputs) -> EventBinding:
    if require_value(environment, "GITHUB_EVENT_NAME") != "pull_request":
        fail("supported event is pull_request")
    if PULL_MERGE_REF.fullmatch(require_value(environment, "GITHUB_REF")) is None:
        fail("supported ref is refs/pull/<number>/merge")
    if require_value(environment, "GITHUB_SHA") != inputs.candidate:
        fail("candidate input does not match GITHUB_SHA")
    workspace = absolute_directory(
        require_value(environment, "GITHUB_WORKSPACE"), "GITHUB_WORKSPACE"
    )
    action_path = absolute_directory(
        require_value(environment, "GITHUB_ACTION_PATH"), "GITHUB_ACTION_PATH"
    )
    if action_path.resolve().is_relative_to(workspace.resolve()):
        fail("Action path must not be inside GITHUB_WORKSPACE")
    event_path = absolute_file(require_value(environment, "GITHUB_EVENT_PATH"), "GITHUB_EVENT_PATH")
    document = read_event(event_path)
    pull_request = object_at(document.get("pull_request"), "event pull_request")
    base = string_at(pull_request.get("base"), "event pull_request.base", "sha")
    head = string_at(pull_request.get("head"), "event pull_request.head", "sha")
    if base != inputs.base:
        fail("base input does not match the event")
    if head != inputs.head:
        fail("head input does not match the event")
    if len(action_path.parents) <= ACTION_ROOT_PARENT_INDEX:
        fail("GITHUB_ACTION_PATH is not an Action subdirectory")
    return EventBinding(workspace, action_path.parents[ACTION_ROOT_PARENT_INDEX], inputs)


def create_work_directory(environment: Mapping[str, str]) -> WorkDirectory:
    runner_temp = environment.get("RUNNER_TEMP")
    if runner_temp is None:
        fail("RUNNER_TEMP is not set")
    parent = Path(runner_temp)
    if not parent.is_absolute() or not parent.is_dir():
        fail("RUNNER_TEMP must be an absolute directory")
    try:
        root = Path(tempfile.mkdtemp(prefix="valado-policy-guard-", dir=parent))
        temp = root / "tmp"
        home = root / "home"
        temp.mkdir()
        home.mkdir()
    except OSError as error:
        raise GuardDriverError("cannot create a private work directory") from error
    return WorkDirectory(root, temp, home)

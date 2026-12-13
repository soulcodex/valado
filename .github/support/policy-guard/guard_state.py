"""Trusted Action work-directory and prepared-state persistence."""

from __future__ import annotations

import json
import tempfile
from dataclasses import dataclass
from pathlib import Path
from typing import Mapping, cast

from guard_action import ActionInputs, EventBinding
from guard_result import GuardDriverError, fail, object_at, string_at


@dataclass(frozen=True)
class WorkDirectory:
    root: Path
    temp: Path
    home: Path
    bin: Path
    xdg: Path


@dataclass(frozen=True)
class PreparedState:
    inputs: ActionInputs
    workspace: Path
    installer: Path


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
        binary = root / "bin"
        xdg = root / "xdg"
        for directory in (temp, home, binary, xdg):
            directory.mkdir()
    except OSError as error:
        raise GuardDriverError("cannot create a private work directory") from error
    return WorkDirectory(root, temp, home, binary, xdg)


def installer_path(binding: EventBinding) -> Path:
    path = binding.action_root / "install.sh"
    if not path.is_file():
        fail("trusted installer is unavailable")
    return path


def state_document(binding: EventBinding, installer: Path) -> dict[str, object]:
    inputs = binding.inputs
    return {
        "workspace": str(binding.workspace),
        "installer": str(installer),
        "inputs": {
            "cli_version": inputs.cli_version,
            "base": inputs.base,
            "candidate": inputs.candidate,
            "head": inputs.head,
            "adapter": inputs.adapter,
            "projects": list(inputs.projects),
            "go_version": inputs.go_version,
            "goos": inputs.goos,
            "goarch": inputs.goarch,
            "cgo": inputs.cgo,
            "config": inputs.config,
            "controls": list(inputs.controls),
        },
    }


def prepare_work(binding: EventBinding, work: WorkDirectory) -> PreparedState:
    installer = installer_path(binding)
    (work.root / "installer").write_text(str(installer), encoding="utf-8")
    document = state_document(binding, installer)
    (work.root / "state.json").write_text(
        json.dumps(document, sort_keys=True) + "\n", encoding="utf-8"
    )
    return PreparedState(binding.inputs, binding.workspace, installer)


def string_list_at(value: object, label: str) -> tuple[str, ...]:
    if not isinstance(value, list):
        fail(f"{label} is not a string list")
    result: list[str] = []
    for entry in cast(list[object], value):
        if not isinstance(entry, str):
            fail(f"{label} is not a string list")
        result.append(entry)
    return tuple(result)


def read_state(work: Path) -> PreparedState:
    try:
        document = object_at(json.loads((work / "state.json").read_bytes()), "guard state")
    except (OSError, UnicodeDecodeError, json.JSONDecodeError) as error:
        raise GuardDriverError("guard state is unavailable") from error
    inputs = object_at(document.get("inputs"), "guard state inputs")
    adapter = string_at(inputs, "guard state inputs", "adapter")
    if adapter not in {"go", "typescript"}:
        fail("guard state adapter is not recognized")
    values = ActionInputs(
        cli_version=string_at(inputs, "guard state inputs", "cli_version"),
        base=string_at(inputs, "guard state inputs", "base"),
        candidate=string_at(inputs, "guard state inputs", "candidate"),
        head=string_at(inputs, "guard state inputs", "head"),
        adapter=adapter,
        projects=string_list_at(inputs.get("projects"), "guard state projects"),
        go_version=string_at(inputs, "guard state inputs", "go_version"),
        goos=string_at(inputs, "guard state inputs", "goos"),
        goarch=string_at(inputs, "guard state inputs", "goarch"),
        cgo=string_at(inputs, "guard state inputs", "cgo"),
        config=string_at(inputs, "guard state inputs", "config"),
        controls=string_list_at(inputs.get("controls"), "guard state controls"),
    )
    workspace = Path(string_at(document, "guard state", "workspace"))
    installer = Path(string_at(document, "guard state", "installer"))
    return PreparedState(values, workspace, installer)


def work_directory(value: str) -> Path:
    path = Path(value)
    if not path.is_absolute() or not path.is_dir():
        fail("guard work directory is not an absolute directory")
    return path

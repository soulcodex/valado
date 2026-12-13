"""Pure merge-parent validation and inert Action argument preparation."""

from __future__ import annotations

from pathlib import Path

from guard_action import ActionInputs
from guard_result import fail
from guard_state import WorkDirectory

MERGE_PARENT_COUNT = 2


def guard_arguments(inputs: ActionInputs, workspace: Path) -> list[str]:
    command = [
        "guard",
        str(workspace),
        "--base",
        inputs.base,
        "--candidate",
        inputs.candidate,
        "--adapter",
        inputs.adapter,
        "--format",
        "json",
        "--config",
        inputs.config,
    ]
    if inputs.adapter == "go":
        command.extend(
            (
                "--go-version",
                inputs.go_version,
                "--goos",
                inputs.goos,
                "--goarch",
                inputs.goarch,
                "--cgo",
                inputs.cgo,
            )
        )
    else:
        for project in inputs.projects:
            command.extend(("--project", project))
    for control in inputs.controls:
        command.extend(("--control", control))
    return command


def installer_arguments(inputs: ActionInputs, work: WorkDirectory) -> list[str]:
    command = [
        "--version",
        inputs.cli_version,
        "--bin-dir",
        str(work.bin),
        "--strict-signature",
    ]
    if inputs.adapter == "typescript":
        command.extend(("--adapter", "typescript"))
    return command


def write_arguments(path: Path, arguments: list[str]) -> None:
    for argument in arguments:
        if "\0" in argument:
            fail("prepared argument contains a NUL byte")
    path.write_bytes(b"".join(argument.encode("utf-8") + b"\0" for argument in arguments))


def verify_merge_parents(tokens: list[str], inputs: ActionInputs) -> None:
    if len(tokens) != MERGE_PARENT_COUNT + 1:
        fail("candidate is not a two-parent merge result")
    if tokens[0] != inputs.candidate:
        fail("candidate revision is missing")
    if tokens[1] != inputs.base or tokens[2] != inputs.head:
        fail("candidate merge parents do not match the event")

#!/usr/bin/env python3
"""Narrow data preparation and validation for the Valado policy guard Action."""

from __future__ import annotations

import argparse
import os
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import assert_never

# Isolated mode omits the support directory, so add this trusted directory explicitly.
sys.path.insert(0, str(Path(__file__).resolve().parent))

from guard_action import bind_event, read_inputs, validate_runner  # noqa: E402
from guard_process import (  # noqa: E402
    guard_arguments,
    installer_arguments,
    verify_merge_parents,
    write_arguments,
)
from guard_result import GuardDriverError, decode_guard_result, fail, publish  # noqa: E402
from guard_state import (  # noqa: E402
    create_work_directory,
    prepare_work,
    read_state,
    work_directory,
)

EXIT_HARNESS_FAILURE = 2


@dataclass(frozen=True, slots=True)
class PrepareCommand:
    pass


@dataclass(frozen=True, slots=True)
class ParentsCommand:
    work: str


@dataclass(frozen=True, slots=True)
class ResultCommand:
    work: str


type GuardCommand = PrepareCommand | ParentsCommand | ResultCommand


def write_diagnostic(work_root: Path, message: str) -> None:
    try:
        (work_root / "diagnostics.txt").write_text(f"{message}\n", encoding="utf-8")
    except OSError:
        pass


def publish_work_path(environment: dict[str, str], work_root: Path) -> None:
    output_path = environment.get("GITHUB_OUTPUT")
    if output_path is None:
        fail("GITHUB_OUTPUT is not set")
    path = Path(output_path)
    if not path.is_absolute():
        fail("GITHUB_OUTPUT must be an absolute file")
    value = str(work_root)
    if "\n" in value or "\r" in value:
        fail("guard work path contains a line break")
    try:
        with path.open("a", encoding="utf-8") as handle:
            handle.write(f"work-path={value}\n")
    except OSError as error:
        raise GuardDriverError("cannot publish the guard work path") from error


def prepare(environment: dict[str, str]) -> int:
    work = None
    try:
        work = create_work_directory(environment)
        validate_runner(environment)
        inputs = read_inputs(environment)
        binding = bind_event(environment, inputs)
        prepare_work(binding, work)
        write_arguments(work.root / "install-args.bin", installer_arguments(inputs, work))
        write_arguments(work.root / "guard-args.bin", guard_arguments(inputs, binding.workspace))
        publish_work_path(environment, work.root)
        return 0
    except GuardDriverError as error:
        if work is not None:
            write_diagnostic(work.root, str(error))
            print(f"policy-guard: {error} (evidence: {work.root})", file=sys.stderr)
        else:
            print(f"policy-guard: {error}", file=sys.stderr)
        return EXIT_HARNESS_FAILURE
    except OSError:
        if work is not None:
            write_diagnostic(work.root, "Action I/O failed")
            print(f"policy-guard: Action I/O failed (evidence: {work.root})", file=sys.stderr)
        else:
            print("policy-guard: Action I/O failed", file=sys.stderr)
        return EXIT_HARNESS_FAILURE


def parents(work_value: str) -> int:
    try:
        work = work_directory(work_value)
        state = read_state(work)
        try:
            text = (work / "merge-parents.txt").read_text(encoding="ascii")
        except (OSError, UnicodeDecodeError) as error:
            raise GuardDriverError("candidate merge parents are unreadable") from error
        verify_merge_parents(text.split(), state.inputs)
        return 0
    except GuardDriverError as error:
        print(f"policy-guard: {error}", file=sys.stderr)
        return EXIT_HARNESS_FAILURE


def result(work_value: str, environment: dict[str, str]) -> int:
    try:
        work = work_directory(work_value)
        state = read_state(work)
        try:
            raw = (work / "guard-result.json").read_bytes()
        except OSError as error:
            raise GuardDriverError("guard result is unavailable") from error
        envelope = decode_guard_result(
            raw, state.inputs.base, state.inputs.candidate, state.inputs.expected_context()
        )
        publish(environment.get("GITHUB_OUTPUT"), envelope, work / "guard-result.json")
        return 0
    except GuardDriverError as error:
        print(f"policy-guard: {error}", file=sys.stderr)
        return EXIT_HARNESS_FAILURE


def parse_arguments(arguments: list[str]) -> GuardCommand:
    parser = argparse.ArgumentParser(prog="guard.py")
    subcommands = parser.add_subparsers(dest="command", required=True)
    subcommands.add_parser("prepare", help="validate context and prepare inert guard data")
    parents_parser = subcommands.add_parser("parents", help="validate captured merge parents")
    parents_parser.add_argument("--work", required=True)
    result_parser = subcommands.add_parser("result", help="validate and publish guard outputs")
    result_parser.add_argument("--work", required=True)
    match vars(parser.parse_args(arguments)):
        case {"command": "prepare"}:
            return PrepareCommand()
        case {"command": "parents", "work": str(work)}:
            return ParentsCommand(work)
        case {"command": "result", "work": str(work)}:
            return ResultCommand(work)
    raise TypeError("guard parser produced an invalid command")


def main(arguments: list[str]) -> int:
    options = parse_arguments(arguments)
    match options:
        case PrepareCommand():
            return prepare(dict(os.environ))
        case ParentsCommand(work):
            return parents(work)
        case ResultCommand(work):
            return result(work, dict(os.environ))
    assert_never(options)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

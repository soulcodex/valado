#!/usr/bin/env python3
"""Trusted GitHub composite Action driver for the Valado change guard."""

from __future__ import annotations

import os
import sys
from pathlib import Path

# Isolated mode omits the script directory, so add this trusted Action directory explicitly.
sys.path.insert(0, str(Path(__file__).resolve().parent))

from guard_action import (  # noqa: E402
    WorkDirectory,
    bind_event,
    create_work_directory,
    read_inputs,
    validate_runner,
)
from guard_process import (  # noqa: E402
    acquire,
    invoke_guard,
    verify_merge_parents,
)
from guard_result import GuardDriverError, decode_guard_result, publish  # noqa: E402

EXIT_HARNESS_FAILURE = 2


def write_diagnostic(work: WorkDirectory, message: str) -> None:
    try:
        (work.root / "diagnostics.txt").write_text(f"{message}\n", encoding="utf-8")
    except OSError:
        pass


def execute(work: WorkDirectory, environment: dict[str, str]) -> int:
    validate_runner(environment)
    inputs = read_inputs(environment)
    binding = bind_event(environment, inputs)
    verify_merge_parents(binding, work, environment)
    binary = acquire(binding, work, environment)
    returncode = invoke_guard(binary, binding, work, environment)
    if returncode != 0:
        write_diagnostic(work, f"guard exited {returncode}")
        print(f"policy-guard: guard exited {returncode}; evidence: {work.root}", file=sys.stderr)
        return returncode if returncode > 0 else EXIT_HARNESS_FAILURE
    raw = (work.root / "guard-result.json").read_bytes()
    envelope = decode_guard_result(raw, inputs.base, inputs.candidate, inputs.expected_context())
    publish(environment.get("GITHUB_OUTPUT"), envelope, work.root / "guard-result.json")
    return 0


def run(environment: dict[str, str]) -> int:
    try:
        work = create_work_directory(environment)
    except GuardDriverError as error:
        print(f"policy-guard: {error}", file=sys.stderr)
        return EXIT_HARNESS_FAILURE
    try:
        return execute(work, environment)
    except GuardDriverError as error:
        write_diagnostic(work, str(error))
        print(f"policy-guard: {error}; evidence: {work.root}", file=sys.stderr)
        return EXIT_HARNESS_FAILURE
    except OSError:
        write_diagnostic(work, "Action I/O failed")
        print(f"policy-guard: Action I/O failed; evidence: {work.root}", file=sys.stderr)
        return EXIT_HARNESS_FAILURE


def main() -> int:
    return run(dict(os.environ))


if __name__ == "__main__":
    sys.exit(main())

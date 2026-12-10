"""Trusted acquisition, native Git binding and one guard invocation."""

from __future__ import annotations

import os
import shutil
import subprocess
from pathlib import Path
from typing import Mapping

from guard_action import EventBinding, WorkDirectory
from guard_result import GuardDriverError, fail

CLI_VERSION_PREFIX = "valado version "
MERGE_PARENT_COUNT = 2


def resolve_tool(environment: Mapping[str, str], name: str) -> str:
    path = environment.get("PATH")
    if path is None:
        fail("PATH is not set")
    located = shutil.which(name, path=path)
    if located is None:
        fail(f"required tool is unavailable: {name}")
    return located


def git_environment(environment: Mapping[str, str], work: WorkDirectory) -> dict[str, str]:
    path = environment.get("PATH")
    if path is None:
        fail("PATH is not set")
    return {
        "PATH": path,
        "HOME": str(work.home),
        "TMPDIR": str(work.temp),
        "TEMP": str(work.temp),
        "TMP": str(work.temp),
        "LC_ALL": "C",
        "GIT_CONFIG_NOSYSTEM": "1",
        "GIT_CONFIG_GLOBAL": os.devnull,
        "GIT_ATTR_NOSYSTEM": "1",
        "GIT_OPTIONAL_LOCKS": "0",
        "GIT_NO_LAZY_FETCH": "1",
        "GIT_NO_REPLACE_OBJECTS": "1",
        "GIT_TERMINAL_PROMPT": "0",
        "GIT_PAGER": "cat",
    }


def run_to_files(
    command: list[str],
    *,
    cwd: Path,
    env: Mapping[str, str],
    stdout: Path,
    stderr: Path,
) -> int:
    try:
        with stdout.open("wb") as out, stderr.open("wb") as err:
            completed = subprocess.run(  # noqa: S603 - trusted executable, structured argv, no shell
                command, cwd=cwd, env=dict(env), stdout=out, stderr=err, check=False
            )
    except OSError as error:
        raise GuardDriverError("could not execute a trusted tool") from error
    return completed.returncode


def verify_merge_parents(
    binding: EventBinding, work: WorkDirectory, environment: Mapping[str, str]
) -> None:
    git = resolve_tool(environment, "git")
    command = [
        git,
        "--no-replace-objects",
        "-C",
        str(binding.workspace),
        "rev-list",
        "--parents",
        "-n",
        "1",
        binding.inputs.candidate,
    ]
    stdout_path = work.root / "merge-parents.txt"
    stderr_path = work.root / "merge-parents.err"
    returncode = run_to_files(
        command,
        cwd=work.root,
        env=git_environment(environment, work),
        stdout=stdout_path,
        stderr=stderr_path,
    )
    if returncode != 0:
        fail("candidate merge history is unavailable")
    try:
        text = stdout_path.read_text(encoding="ascii")
    except (OSError, UnicodeDecodeError) as error:
        raise GuardDriverError("candidate merge parents are unreadable") from error
    tokens = text.split()
    if len(tokens) != MERGE_PARENT_COUNT + 1:
        fail("candidate is not a two-parent merge result")
    if tokens[0] != binding.inputs.candidate:
        fail("candidate revision is missing")
    if tokens[1] != binding.inputs.base or tokens[2] != binding.inputs.head:
        fail("candidate merge parents do not match the event")


def execution_environment(
    environment: Mapping[str, str], work: WorkDirectory, adapter: str
) -> dict[str, str]:
    result = dict(environment)
    result["TMPDIR"] = str(work.temp)
    result["TEMP"] = str(work.temp)
    result["TMP"] = str(work.temp)
    if adapter == "typescript":
        xdg = work.root / "xdg"
        xdg.mkdir(exist_ok=True)
        result["XDG_DATA_HOME"] = str(xdg)
    return result


def verify_cli_version(
    binary: Path, cli_version: str, work: WorkDirectory, environment: Mapping[str, str]
) -> None:
    try:
        completed = subprocess.run(  # noqa: S603 - trusted acquired executable, structured argv
            [str(binary), "--version"],
            cwd=work.root,
            env=dict(environment),
            capture_output=True,
            check=False,
        )
    except OSError as error:
        raise GuardDriverError("could not execute the acquired CLI") from error
    (work.root / "cli-version.stdout").write_bytes(completed.stdout)
    (work.root / "cli-version.stderr").write_bytes(completed.stderr)
    expected = f"{CLI_VERSION_PREFIX}{cli_version}\n".encode()
    if completed.returncode != 0:
        fail("acquired CLI version check failed")
    if completed.stdout != expected or completed.stderr != b"":
        fail("acquired CLI does not match the selected release")


def acquire(binding: EventBinding, work: WorkDirectory, environment: Mapping[str, str]) -> Path:
    installer = binding.action_root / "install.sh"
    if not installer.is_file():
        fail("trusted installer is unavailable")
    shell = resolve_tool(environment, "sh")
    bin_dir = work.root / "bin"
    command = [
        shell,
        str(installer),
        "--version",
        binding.inputs.cli_version,
        "--bin-dir",
        str(bin_dir),
        "--strict-signature",
    ]
    if binding.inputs.adapter == "typescript":
        command.extend(("--adapter", "typescript"))
    execution_env = execution_environment(environment, work, binding.inputs.adapter)
    returncode = run_to_files(
        command,
        cwd=work.root,
        env=execution_env,
        stdout=work.root / "install.stdout",
        stderr=work.root / "install.stderr",
    )
    if returncode != 0:
        fail("trusted CLI acquisition failed")
    binary = bin_dir / "valado"
    if not binary.is_file() or not os.access(binary, os.X_OK):
        fail("trusted CLI acquisition produced no executable")
    verify_cli_version(binary, binding.inputs.cli_version, work, execution_env)
    return binary


def guard_command(binary: Path, binding: EventBinding) -> list[str]:
    inputs = binding.inputs
    command = [
        str(binary),
        "guard",
        str(binding.workspace),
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


def invoke_guard(
    binary: Path, binding: EventBinding, work: WorkDirectory, environment: Mapping[str, str]
) -> int:
    return run_to_files(
        guard_command(binary, binding),
        cwd=work.root,
        env=execution_environment(environment, work, binding.inputs.adapter),
        stdout=work.root / "guard-result.json",
        stderr=work.root / "guard.stderr",
    )

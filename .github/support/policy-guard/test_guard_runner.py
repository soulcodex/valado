"""Test-only runner for the staged policy guard Action steps."""

from __future__ import annotations

import os
import subprocess
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import Mapping

from test_guard_fixture_data import PASSTHROUGH_INSTALLER
from test_guard_fixtures import (
    ActionFixture,
    DriverSelection,
    RepositoryFixture,
    create_action_fixture,
    require_tool,
    write_event,
)
from test_guard_support import (
    FakeCliCase,
    LiveCliCase,
    driver_environment,
    evidence_directory,
    read_output_file,
    read_outputs,
    write_fake_cli,
)

SIGNAL_BASE = 128


@dataclass(frozen=True)
class FakeRun:
    fixture: ActionFixture
    completed: subprocess.CompletedProcess[bytes]
    result_path: Path
    guard_marker: Path
    argv_path: Path


@dataclass(frozen=True)
class LiveRun:
    fixture: ActionFixture
    completed: subprocess.CompletedProcess[bytes]
    evidence: Path | None
    result: bytes | None
    outputs: dict[str, str]


class DriverStepError(RuntimeError):
    def __init__(self, message: str, work: Path, returncode: int = 2) -> None:
        super().__init__(message)
        self.message = message
        self.work = work
        self.returncode = returncode


def completed(
    returncode: int, stdout: bytes = b"", stderr: bytes = b""
) -> subprocess.CompletedProcess[bytes]:
    return subprocess.CompletedProcess([], returncode, stdout, stderr)


def read_work_arguments(path: Path) -> list[str]:
    data = path.read_bytes()
    if data and not data.endswith(b"\0"):
        raise RuntimeError(f"argument file is not NUL-terminated: {path}")
    return [entry.decode("utf-8") for entry in data.split(b"\0")[:-1]]


def run_to_files(
    command: list[str],
    *,
    cwd: Path,
    env: Mapping[str, str],
    stdout: Path,
    stderr: Path,
) -> subprocess.CompletedProcess[bytes]:
    with stdout.open("wb") as out, stderr.open("wb") as err:
        return subprocess.run(  # noqa: S603 - trusted fixture tools, structured argv
            command, cwd=cwd, env=dict(env), stdout=out, stderr=err, check=False
        )


def action_git_environment(work: Path, environment: Mapping[str, str]) -> dict[str, str]:
    return {
        "PATH": environment.get("PATH", ""),
        "HOME": str(work / "home"),
        "TMPDIR": str(work / "tmp"),
        "TEMP": str(work / "tmp"),
        "TMP": str(work / "tmp"),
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


def run_driver(
    fixture: ActionFixture, environment: Mapping[str, str]
) -> subprocess.CompletedProcess[bytes]:
    helper = fixture.root / ".github" / "support" / "policy-guard" / "guard.py"
    prepare_environment = dict(environment)
    prepare_environment["GITHUB_OUTPUT"] = str(fixture.prepare_output_path)
    prepare = subprocess.run(  # noqa: S603 - trusted Python interpreter and helper entrypoint
        [sys.executable, "-I", str(helper), "prepare"],
        cwd=fixture.root,
        env=prepare_environment,
        capture_output=True,
        check=False,
    )
    if prepare.returncode != 0:
        return prepare
    outputs = read_output_file(fixture.prepare_output_path)
    work_value = outputs.get("work-path")
    if work_value is None:
        return completed(2, stderr=b"policy-guard: prepare did not publish a work path\n")
    work = Path(work_value)
    try:
        git_status = run_to_files(
            [
                require_tool("git"),
                "--no-replace-objects",
                "-C",
                str(fixture.workspace),
                "rev-list",
                "--parents",
                "-n",
                "1",
                environment["VALADO_CANDIDATE"],
            ],
            cwd=fixture.root,
            env=action_git_environment(work, environment),
            stdout=work / "merge-parents.txt",
            stderr=work / "merge-parents.err",
        )
        if git_status.returncode != 0:
            raise DriverStepError("candidate merge history is unavailable", work)
        parents = subprocess.run(  # noqa: S603 - trusted helper, structured argv
            [sys.executable, "-I", str(helper), "parents", "--work", str(work)],
            cwd=fixture.root,
            env=dict(environment),
            capture_output=True,
            check=False,
        )
        if parents.returncode != 0:
            return parents
        return run_acquired_steps(helper, fixture, environment, work)
    except DriverStepError as error:
        return completed(
            error.returncode,
            stderr=f"policy-guard: {error.message} (evidence: {error.work})\n".encode(),
        )


def run_acquired_steps(
    helper: Path,
    fixture: ActionFixture,
    environment: Mapping[str, str],
    work: Path,
) -> subprocess.CompletedProcess[bytes]:
    installer = Path((work / "installer").read_text(encoding="utf-8"))
    install_environment = dict(environment)
    install_environment.update(
        {"TMPDIR": str(work / "tmp"), "TEMP": str(work / "tmp"), "TMP": str(work / "tmp")}
    )
    if environment["VALADO_ADAPTER"] == "typescript":
        install_environment["XDG_DATA_HOME"] = str(work / "xdg")
    installed = subprocess.run(  # noqa: S603 - trusted installer, structured argv, no shell
        [require_tool("sh"), str(installer), *read_work_arguments(work / "install-args.bin")],
        cwd=work,
        env=install_environment,
        capture_output=True,
        check=False,
    )
    (work / "install.stdout").write_bytes(installed.stdout)
    (work / "install.stderr").write_bytes(installed.stderr)
    if installed.returncode != 0:
        raise DriverStepError("trusted CLI acquisition failed", work)
    binary = work / "bin" / "valado"
    if not binary.is_file() or not os.access(binary, os.X_OK):
        raise DriverStepError("trusted CLI acquisition produced no executable", work)
    version = subprocess.run(  # noqa: S603 - trusted acquired executable, structured argv
        [str(binary), "--version"],
        cwd=work,
        env=install_environment,
        capture_output=True,
        check=False,
    )
    (work / "cli-version.stdout").write_bytes(version.stdout)
    (work / "cli-version.stderr").write_bytes(version.stderr)
    expected = f"valado version {environment['VALADO_CLI_VERSION']}\n".encode()
    if version.returncode != 0:
        raise DriverStepError("acquired CLI version check failed", work)
    if version.stdout != expected or version.stderr:
        raise DriverStepError("acquired CLI does not match the selected release", work)
    guard_status = run_to_files(
        [str(binary), *read_work_arguments(work / "guard-args.bin")],
        cwd=work,
        env=install_environment,
        stdout=work / "guard-result.json",
        stderr=work / "guard.stderr",
    )
    if guard_status.returncode != 0:
        status = (
            2
            if guard_status.returncode < 0 or guard_status.returncode >= SIGNAL_BASE
            else guard_status.returncode
        )
        raise DriverStepError(f"guard exited {status}", work, status)
    return subprocess.run(  # noqa: S603 - trusted helper, structured argv
        [sys.executable, "-I", str(helper), "result", "--work", str(work)],
        cwd=fixture.root,
        env=dict(environment),
        capture_output=True,
        check=False,
    )


def run_fake_driver(
    base: Path,
    repository: RepositoryFixture,
    selection: DriverSelection,
    case: FakeCliCase,
    fixture: ActionFixture | None = None,
) -> FakeRun:
    fake_cli = base / "fake-valado"
    write_fake_cli(fake_cli, reported_version=case.reported_version)
    result_path = base / "fake-result.json"
    result_path.write_bytes(case.result)
    if fixture is None:
        fixture = create_action_fixture(base, repository.root, case.installer)
    if not case.install:
        (fixture.root / "install.sh").unlink()
    if case.event is None:
        write_event(fixture, selection.base, selection.head)
    else:
        fixture.event_path.write_text(str(case.event), encoding="utf-8")
    guard_marker = base / "guard-ran.txt"
    argv_path = base / "argv.txt"
    environment = driver_environment(
        fixture,
        selection,
        overrides=case.overrides,
        extra={
            "VALADO_TEST_INSTALL_SOURCE": str(fake_cli),
            "VALADO_TEST_INSTALLER_MARKER": str(fixture.installer_marker),
            "VALADO_TEST_GUARD_MARKER": str(guard_marker),
            "VALADO_TEST_ARGV_FILE": str(argv_path),
            "VALADO_TEST_RESULT_FILE": str(result_path),
            "VALADO_TEST_EXIT": str(case.exit_code),
            "VALADO_TEST_SIGNAL": "1" if case.signal else "0",
            "VALADO_TEST_REQUIRE_XDG": "1" if selection.adapter == "typescript" else "0",
        },
    )
    completed_run = run_driver(fixture, environment)
    return FakeRun(fixture, completed_run, result_path, guard_marker, argv_path)


def run_live_driver(
    binary: Path,
    base: Path,
    repository: RepositoryFixture,
    selection: DriverSelection,
    case: LiveCliCase,
) -> LiveRun:
    fixture = create_action_fixture(base, repository.root, PASSTHROUGH_INSTALLER)
    write_event(fixture, selection.base, selection.head)
    overrides = dict(case.overrides or {})
    overrides["VALADO_CONTROLS"] = case.controls
    environment = driver_environment(
        fixture,
        selection,
        overrides=overrides,
        extra={
            "VALADO_TEST_INSTALL_SOURCE": str(binary),
            "VALADO_TEST_INSTALLER_MARKER": str(fixture.installer_marker),
            "VALADO_TEST_REQUIRE_XDG": "1" if selection.adapter == "typescript" else "0",
        },
    )
    completed_run = run_driver(fixture, environment)
    evidence = evidence_directory(fixture)
    result_path = None if evidence is None else evidence / "guard-result.json"
    result = None if result_path is None or not result_path.is_file() else result_path.read_bytes()
    return LiveRun(fixture, completed_run, evidence, result, read_outputs(fixture))

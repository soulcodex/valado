"""Shared driver, result and envelope helpers for policy guard behavior tests."""

from __future__ import annotations

import json
import os
import subprocess
import tempfile
import unicodedata
from dataclasses import dataclass
from pathlib import Path
from typing import Mapping

from test_guard_fixture_data import CLI_VERSION, PASSTHROUGH_INSTALLER
from test_guard_fixtures import (
    ActionFixture,
    DriverSelection,
    FixtureError,
    Native,
    RepositoryFixture,
    base_environment,
    object_from_json,
)


@dataclass(frozen=True)
class FakeCliCase:
    result: bytes = b""
    exit_code: int = 0
    installer: str = PASSTHROUGH_INSTALLER
    reported_version: str = CLI_VERSION
    install: bool = True
    signal: bool = False
    overrides: Mapping[str, str] | None = None
    event: object | None = None


@dataclass(frozen=True)
class LiveCliCase:
    controls: str = ""
    overrides: Mapping[str, str] | None = None


def driver_environment(
    fixture: ActionFixture,
    selection: DriverSelection,
    *,
    overrides: Mapping[str, str] | None = None,
    extra: Mapping[str, str] | None = None,
) -> dict[str, str]:
    environment = {
        "PATH": os.environ.get("PATH", ""),
        "HOME": os.environ.get("HOME", ""),
        "PYTHONDONTWRITEBYTECODE": "1",
        "GITHUB_ACTION_PATH": str(fixture.action_path),
        "GITHUB_WORKSPACE": str(fixture.workspace),
        "GITHUB_EVENT_NAME": "pull_request",
        "GITHUB_EVENT_PATH": str(fixture.event_path),
        "GITHUB_REF": "refs/pull/7/merge",
        "GITHUB_SHA": selection.candidate,
        "RUNNER_OS": "Linux",
        "RUNNER_ARCH": "X64",
        "RUNNER_ENVIRONMENT": "github-hosted",
        "RUNNER_TEMP": str(fixture.runner_temp),
        "GITHUB_OUTPUT": str(fixture.output_path),
        "VALADO_CLI_VERSION": selection.cli_version,
        "VALADO_BASE": selection.base,
        "VALADO_CANDIDATE": selection.candidate,
        "VALADO_HEAD": selection.head,
        "VALADO_ADAPTER": selection.adapter,
        "VALADO_PROJECTS": "\n".join(selection.projects),
        "VALADO_CONFIG": "valado.yaml",
        "VALADO_CONTROLS": "",
    }
    if selection.adapter == "go":
        environment.update(
            {
                "VALADO_GO_VERSION": selection.native.go_version,
                "VALADO_GOOS": selection.native.goos,
                "VALADO_GOARCH": selection.native.goarch,
                "VALADO_CGO": selection.native.cgo,
            }
        )
    else:
        environment.update(
            {
                "VALADO_GO_VERSION": "",
                "VALADO_GOOS": "",
                "VALADO_GOARCH": "",
                "VALADO_CGO": "",
            }
        )
    if overrides is not None:
        environment.update(overrides)
    if extra is not None:
        environment.update(extra)
    return environment


def read_output_file(path: Path) -> dict[str, str]:
    if not path.exists():
        return {}
    values: dict[str, str] = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        name, separator, value = line.partition("=")
        if not separator:
            raise FixtureError(f"invalid GITHUB_OUTPUT line: {line}")
        values[name] = value
    return values


def read_outputs(fixture: ActionFixture) -> dict[str, str]:
    return read_output_file(fixture.output_path)


def evidence_directory(fixture: ActionFixture) -> Path | None:
    entries = [entry for entry in fixture.runner_temp.iterdir() if entry.is_dir()]
    if not entries:
        return None
    if len(entries) != 1:
        raise FixtureError(f"expected one evidence directory, found {len(entries)}")
    return entries[0]


def write_fake_cli(path: Path, *, reported_version: str = CLI_VERSION) -> None:
    script = f"""#!/bin/sh
set -eu

if [ "${{1:-}}" = "--version" ]; then
  printf 'valado version {reported_version}\\n'
  exit 0
fi

if [ "${{1:-}}" = "guard" ]; then
  printf 'guard\\n' >> "$VALADO_TEST_GUARD_MARKER"
  if [ "${{VALADO_TEST_REQUIRE_XDG:-0}}" = "1" ]; then
    [ -n "${{XDG_DATA_HOME:-}}" ] || exit 66
  fi
  if [ "${{VALADO_TEST_SIGNAL:-0}}" = "1" ]; then
    kill -TERM $$
  fi
  if [ -n "${{VALADO_TEST_ARGV_FILE:-}}" ]; then
    : > "$VALADO_TEST_ARGV_FILE"
    for argument in "$@"; do
      printf '%s\\n' "$argument" >> "$VALADO_TEST_ARGV_FILE"
    done
  fi
  if [ -n "${{VALADO_TEST_RESULT_FILE:-}}" ]; then
    cat "$VALADO_TEST_RESULT_FILE"
  fi
  exit "${{VALADO_TEST_EXIT:-0}}"
fi

exit 64
"""
    path.write_text(script, encoding="utf-8")
    path.chmod(0o755)


def run_direct_guard(
    binary: Path,
    repository: RepositoryFixture,
    selection: DriverSelection,
    controls: tuple[str, ...] = (),
) -> subprocess.CompletedProcess[bytes]:
    command = [
        str(binary),
        "guard",
        str(repository.root),
        "--base",
        selection.base,
        "--candidate",
        selection.candidate,
        "--format",
        "json",
        "--go-version",
        selection.native.go_version,
        "--goos",
        selection.native.goos,
        "--goarch",
        selection.native.goarch,
        "--cgo",
        selection.native.cgo,
        "--config",
        "valado.yaml",
    ]
    for control in controls:
        command.extend(("--control", control))
    with tempfile.TemporaryDirectory(prefix="valado-direct-") as temp:
        environment = base_environment()
        environment.update({"TMPDIR": temp, "TEMP": temp, "TMP": temp})
        return subprocess.run(  # noqa: S603 - trusted built CLI, structured argv, no shell
            command,
            cwd=repository.root,
            env=environment,
            capture_output=True,
            check=False,
        )


def guard_document(completed: subprocess.CompletedProcess[bytes]) -> dict[str, object]:
    return object_from_json(completed.stdout.decode("utf-8"))


def valid_envelope(
    selection: DriverSelection, projects: tuple[str, ...] | None = None
) -> dict[str, object]:
    context = (
        type_script_context(selection, projects)
        if selection.adapter == "typescript"
        else {
            "expected": context_value(selection.native),
            "observed": context_value(selection.native),
            "verified": True,
        }
    )
    return {
        "apiVersion": "valado.soulcodex.link/v1alpha1",
        "kind": "GuardResult",
        "result": "pass",
        "classification": "implementation",
        "base": {"kind": "commit", "oid": selection.base},
        "candidate": {"kind": "commit", "oid": selection.candidate},
        "context": context,
        "technicalReady": True,
        "proposalReviewable": False,
        "reviewRequired": False,
        "findings": [],
    }


def context_value(native: Native) -> dict[str, object]:
    return {
        "goVersion": native.go_version,
        "goos": native.goos,
        "goarch": native.goarch,
        "cgo": native.cgo == "1",
    }


def type_script_context(
    selection: DriverSelection, projects: tuple[str, ...] | None = None
) -> dict[str, object]:
    selected = selection.projects if projects is None else projects
    normalized = sorted(unicodedata.normalize("NFC", project) for project in selected)
    build_id = f"valado-typescript-collector/{selection.cli_version.removeprefix('v')}"
    stable: dict[str, object] = {
        "adapter": "typescript/v1",
        "protocol": "valado-typescript-facts/v1",
        "profile": "oxc-static",
        "projects": normalized,
        "buildId": build_id,
        "lockSha256": "a" * 64,
        "target": "linux/amd64",
        "executableSha256": "b" * 64,
    }
    observed = dict(stable)
    observed["baseline"] = {
        "configuration": "c" * 64,
        "requiredSource": "d" * 64,
        "resolutionInput": "e" * 64,
    }
    observed["candidate"] = {
        "configuration": "f" * 64,
        "requiredSource": "1" * 64,
        "resolutionInput": "2" * 64,
    }
    return {"expected": stable, "observed": observed, "verified": True}


def encode_json(value: object) -> bytes:
    return json.dumps(value).encode()

"""Shared fixtures for the Valado policy guard Action boundary tests."""

from __future__ import annotations

import hashlib
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unicodedata
from dataclasses import dataclass
from pathlib import Path
from typing import Mapping, cast

REPOSITORY_ROOT = Path(__file__).resolve().parents[3]
ACTION_DIRECTORY = REPOSITORY_ROOT / ".github" / "actions" / "policy-guard"
PRODUCTION_MODULES = (
    "guard.py",
    "guard_action.py",
    "guard_process.py",
    "guard_result.py",
)
CLI_VERSION = "v0.1.0"

GO_MOD = "module example.com/guard\n\ngo 1.27.4\n"
MANIFEST = """apiVersion: valado.soulcodex.link/v1alpha1
components:
  a: { paths: ["internal/a/**"] }
  b: { paths: ["internal/b/**"] }
  c: { paths: ["internal/c/**"] }
rules:
  - id: a-deps
    from: a
    allow: { components: [b], kinds: [project] }
  - id: b-leaf
    from: b
    allow: { kinds: [project] }
  - id: c-leaf
    from: c
    allow: { kinds: [project] }
limits: { max_findings: 10 }
"""
ALLOWED_A = """package a

import "example.com/guard/internal/b"

func A() string { return b.B() }
"""
UPDATED_ALLOWED_A = """package a

import "example.com/guard/internal/b"

func A() string { return b.B() + "!" }
"""
FORBIDDEN_A = """package a

import (
	"example.com/guard/internal/b"
	_ "example.com/guard/internal/c"
)

func A() string { return b.B() }
"""
B_SOURCE = 'package b\n\nfunc B() string { return "b" }\n'
C_SOURCE = 'package c\n\nfunc C() string { return "c" }\n'

PASSTHROUGH_INSTALLER = """#!/bin/sh
set -eu

printf 'attempted\\n' >> "$VALADO_TEST_INSTALLER_MARKER"

version=
bin_dir=
adapter=go
strict=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --version) version=$2; shift 2 ;;
    --bin-dir) bin_dir=$2; shift 2 ;;
    --adapter) adapter=$2; shift 2 ;;
    --strict-signature) strict=1; shift ;;
    *) echo "unexpected argument" >&2; exit 64 ;;
  esac
done

[ "$strict" -eq 1 ]
[ "$version" = "v0.1.0" ]
if [ "$adapter" = "typescript" ]; then
  [ -n "${XDG_DATA_HOME:-}" ] || exit 65
fi
mkdir -p "$bin_dir"
cp "$VALADO_TEST_INSTALL_SOURCE" "$bin_dir/valado"
chmod 0755 "$bin_dir/valado"
"""

FAILING_INSTALLER = """#!/bin/sh
set -eu

printf 'attempted\\n' >> "$VALADO_TEST_INSTALLER_MARKER"
echo "simulated acquisition failure" >&2
exit 1
"""

EMPTY_INSTALLER = """#!/bin/sh
set -eu

printf 'attempted\\n' >> "$VALADO_TEST_INSTALLER_MARKER"
exit 0
"""


class FixtureError(RuntimeError):
    pass


@dataclass(frozen=True)
class Native:
    go_version: str
    goos: str
    goarch: str
    cgo: str


@dataclass(frozen=True)
class DriverSelection:
    base: str
    head: str
    candidate: str
    native: Native
    cli_version: str = CLI_VERSION
    adapter: str = "go"
    projects: tuple[str, ...] = ()


@dataclass
class RepositoryFixture:
    root: Path

    def git(self, *args: str) -> str:
        command = [
            require_tool("git"),
            "-c",
            "init.templateDir=",
            "-c",
            f"core.hooksPath={os.devnull}",
            "-C",
            str(self.root),
            *args,
        ]
        return run_checked(command, cwd=self.root, env=fixture_git_environment())

    def write(self, relative: str, content: str) -> None:
        target = self.root / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(content, encoding="utf-8")

    def commit(self, message: str) -> str:
        self.git("add", "-A")
        self.git("commit", "-q", "-m", message)
        return self.head()

    def head(self) -> str:
        return self.git("rev-parse", "HEAD").strip()

    def branch(self, name: str) -> None:
        self.git("checkout", "-q", "-b", name)

    def checkout(self, name: str) -> None:
        self.git("checkout", "-q", name)

    def merge(self, branch: str) -> str:
        self.git("merge", "--no-ff", "-m", "synthetic pull request merge", branch)
        return self.head()


@dataclass
class ActionFixture:
    root: Path
    action_path: Path
    workspace: Path
    runner_temp: Path
    event_path: Path
    output_path: Path
    installer_marker: Path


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
class FakeRun:
    fixture: ActionFixture
    completed: subprocess.CompletedProcess[bytes]
    result_path: Path
    guard_marker: Path
    argv_path: Path


@dataclass(frozen=True)
class LiveCliCase:
    controls: str = ""
    overrides: Mapping[str, str] | None = None


@dataclass(frozen=True)
class LiveRun:
    fixture: ActionFixture
    completed: subprocess.CompletedProcess[bytes]
    evidence: Path | None
    result: bytes | None
    outputs: dict[str, str]


def base_environment() -> dict[str, str]:
    environment = {"PATH": os.environ.get("PATH", ""), "PYTHONDONTWRITEBYTECODE": "1"}
    home = os.environ.get("HOME")
    if home is not None:
        environment["HOME"] = home
    return environment


def fixture_git_environment() -> dict[str, str]:
    environment = base_environment()
    environment.update(
        {
            "GIT_CONFIG_NOSYSTEM": "1",
            "GIT_CONFIG_GLOBAL": os.devnull,
            "GIT_ATTR_NOSYSTEM": "1",
            "GIT_OPTIONAL_LOCKS": "0",
            "GIT_TERMINAL_PROMPT": "0",
            "GIT_PAGER": "cat",
            "LC_ALL": "C",
        }
    )
    return environment


def require_tool(name: str) -> str:
    located = shutil.which(name, path=os.environ.get("PATH"))
    if located is None:
        raise FixtureError(f"required test tool is unavailable: {name}")
    return located


def run_checked(command: list[str], *, cwd: Path, env: Mapping[str, str] | None = None) -> str:
    completed = subprocess.run(  # noqa: S603 - trusted local tools, structured argv, no shell
        command,
        cwd=cwd,
        env=None if env is None else dict(env),
        capture_output=True,
        text=True,
        check=False,
    )
    if completed.returncode != 0:
        raise FixtureError(f"command failed: {command[0]}: {completed.stderr.strip()}")
    return completed.stdout


def object_from_json(text: str) -> dict[str, object]:
    value = json.loads(text)
    if not isinstance(value, dict):
        raise FixtureError("expected a JSON object")
    return cast(dict[str, object], value)


def string_value(values: Mapping[str, object], key: str) -> str:
    value = values.get(key)
    if not isinstance(value, str):
        raise FixtureError(f"missing string value: {key}")
    return value


def native_context() -> Native:
    output = run_checked(
        [require_tool("go"), "env", "-json", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED"],
        cwd=REPOSITORY_ROOT,
        env=base_environment(),
    )
    values = object_from_json(output)
    return Native(
        go_version=string_value(values, "GOVERSION"),
        goos=string_value(values, "GOOS"),
        goarch=string_value(values, "GOARCH"),
        cgo=string_value(values, "CGO_ENABLED"),
    )


def create_repository(base: Path) -> RepositoryFixture:
    root = base / "workspace"
    root.mkdir()
    repository = RepositoryFixture(root)
    repository.git("init", "-q", "-b", "main")
    repository.git("config", "user.email", "guard-action@example.invalid")
    repository.git("config", "user.name", "Guard Action Test")
    repository.write("go.mod", GO_MOD)
    repository.write("internal/a/a.go", ALLOWED_A)
    repository.write("internal/b/b.go", B_SOURCE)
    repository.write("internal/c/c.go", C_SOURCE)
    repository.write("valado.yaml", MANIFEST)
    repository.commit("approved initial policy")
    return repository


def start_feature(repository: RepositoryFixture) -> str:
    base = repository.head()
    repository.branch("feature")
    return base


def finish_feature(repository: RepositoryFixture) -> tuple[str, str]:
    head = repository.head()
    repository.checkout("main")
    candidate = repository.merge("feature")
    return head, candidate


def build_cli(destination: Path) -> Path:
    run_checked(
        [
            require_tool("go"),
            "build",
            "-buildvcs=false",
            "-mod=readonly",
            "-ldflags",
            "-X main.version=0.1.0",
            "-o",
            str(destination),
            "./cmd/valado",
        ],
        cwd=REPOSITORY_ROOT,
        env=base_environment(),
    )
    return destination


def copy_action_modules(destination: Path) -> None:
    destination.mkdir(parents=True, exist_ok=True)
    for module in PRODUCTION_MODULES:
        shutil.copy2(ACTION_DIRECTORY / module, destination / module)


def create_action_fixture(base: Path, workspace: Path, installer: str) -> ActionFixture:
    root = base / "action"
    action_path = root / ".github" / "actions" / "policy-guard"
    copy_action_modules(action_path)
    (root / "install.sh").write_text(installer, encoding="utf-8")
    runner_temp = base / "runner-temp"
    runner_temp.mkdir(mode=0o700)
    return ActionFixture(
        root=root,
        action_path=action_path,
        workspace=workspace,
        runner_temp=runner_temp,
        event_path=base / "event.json",
        output_path=base / "github-output.txt",
        installer_marker=base / "installer-ran.txt",
    )


def write_event(fixture: ActionFixture, base: str, head: str) -> None:
    payload = {"pull_request": {"base": {"sha": base}, "head": {"sha": head}}}
    fixture.event_path.write_text(json.dumps(payload), encoding="utf-8")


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


def run_driver(
    fixture: ActionFixture, environment: Mapping[str, str]
) -> subprocess.CompletedProcess[bytes]:
    return subprocess.run(  # noqa: S603 - trusted Python interpreter and Action entrypoint
        [sys.executable, "-I", str(fixture.action_path / "guard.py")],
        cwd=fixture.root,
        env=dict(environment),
        capture_output=True,
        check=False,
    )


def read_outputs(fixture: ActionFixture) -> dict[str, str]:
    if not fixture.output_path.exists():
        return {}
    values: dict[str, str] = {}
    for line in fixture.output_path.read_text(encoding="utf-8").splitlines():
        name, separator, value = line.partition("=")
        if not separator:
            raise FixtureError(f"invalid GITHUB_OUTPUT line: {line}")
        values[name] = value
    return values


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


def run_fake_driver(
    base: Path,
    repository: RepositoryFixture,
    selection: DriverSelection,
    case: FakeCliCase,
) -> FakeRun:
    fake_cli = base / "fake-valado"
    write_fake_cli(fake_cli, reported_version=case.reported_version)
    result_path = base / "fake-result.json"
    result_path.write_bytes(case.result)
    fixture = create_action_fixture(base, repository.root, case.installer)
    if not case.install:
        (fixture.root / "install.sh").unlink()
    if case.event is None:
        write_event(fixture, selection.base, selection.head)
    else:
        fixture.event_path.write_text(json.dumps(case.event), encoding="utf-8")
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
    completed = run_driver(fixture, environment)
    return FakeRun(fixture, completed, result_path, guard_marker, argv_path)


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
    completed = run_driver(fixture, environment)
    evidence = evidence_directory(fixture)
    result_path = None if evidence is None else evidence / "guard-result.json"
    result = None if result_path is None or not result_path.is_file() else result_path.read_bytes()
    return LiveRun(fixture, completed, evidence, result, read_outputs(fixture))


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


def repository_manifest(root: Path) -> dict[str, tuple[str, int]]:
    manifest: dict[str, tuple[str, int]] = {}
    for path in sorted(root.rglob("*")):
        if not path.is_file():
            continue
        relative = path.relative_to(root).as_posix()
        manifest[relative] = (
            hashlib.sha256(path.read_bytes()).hexdigest(),
            path.stat().st_mode & 0o777,
        )
    return manifest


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
    stable: dict[str, object] = {
        "adapter": "typescript/v1",
        "protocol": "valado-typescript-facts/v1",
        "profile": "oxc-static-v1",
        "projects": normalized,
        "buildId": "valado-typescript-collector/0.1.0",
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

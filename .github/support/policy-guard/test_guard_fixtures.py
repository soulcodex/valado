"""Repository, Action, CLI and environment fixtures for policy guard tests."""

from __future__ import annotations

import json
import os
import shutil
import subprocess
from dataclasses import dataclass
from pathlib import Path
from typing import Mapping, cast

from test_guard_fixture_data import ALLOWED_A, B_SOURCE, C_SOURCE, CLI_VERSION, GO_MOD, MANIFEST

REPOSITORY_ROOT = Path(__file__).resolve().parents[3]
SUPPORT_DIRECTORY = REPOSITORY_ROOT / ".github" / "support" / "policy-guard"
ACTION_DIRECTORY = REPOSITORY_ROOT / ".github" / "actions" / "policy-guard"
PRODUCTION_MODULES = (
    "guard.py",
    "guard_action.py",
    "guard_process.py",
    "guard_result.py",
    "guard_state.py",
)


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

    def verify_isolated(self) -> None:
        dot_git = self.root / ".git"
        if dot_git.is_symlink() or not dot_git.is_dir():
            raise FixtureError("fixture .git is not an isolated directory")
        top = Path(self.git("rev-parse", "--show-toplevel").strip()).resolve()
        if top != self.root.resolve():
            raise FixtureError("fixture worktree root is not canonical")
        git_dir = Path(self.git("rev-parse", "--git-dir").strip())
        common = Path(self.git("rev-parse", "--git-common-dir").strip())
        if not git_dir.is_absolute():
            git_dir = (self.root / git_dir).resolve()
        if not common.is_absolute():
            common = (self.root / common).resolve()
        if git_dir != dot_git.resolve() or common != dot_git.resolve():
            raise FixtureError("fixture Git directory/common directory is not isolated")
        if (common / "objects" / "info" / "alternates").exists():
            raise FixtureError("fixture Git object store must not use alternates")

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
    prepare_output_path: Path
    output_path: Path
    installer_marker: Path


def base_environment() -> dict[str, str]:
    environment = {"PATH": os.environ.get("PATH", ""), "PYTHONDONTWRITEBYTECODE": "1"}
    home = os.environ.get("HOME")
    if home is not None:
        environment["HOME"] = home
    return environment


def fixture_git_environment() -> dict[str, str]:
    environment = base_environment()
    for name in (
        "GIT_DIR",
        "GIT_WORK_TREE",
        "GIT_COMMON_DIR",
        "GIT_INDEX_FILE",
        "GIT_OBJECT_DIRECTORY",
        "GIT_ALTERNATE_OBJECT_DIRECTORIES",
    ):
        environment.pop(name, None)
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
    repository.verify_isolated()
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
        shutil.copy2(SUPPORT_DIRECTORY / module, destination / module)


def create_action_fixture(
    base: Path, workspace: Path, installer: str, runner_temp: Path | None = None
) -> ActionFixture:
    root = base / "action"
    action_path = root / ".github" / "actions" / "policy-guard"
    action_path.mkdir(parents=True, exist_ok=True)
    copy_action_modules(root / ".github" / "support" / "policy-guard")
    (root / "install.sh").write_text(installer, encoding="utf-8")
    if runner_temp is None:
        runner_temp = base / "runner-temp"
        runner_temp.mkdir(mode=0o700)
    else:
        runner_temp.mkdir(parents=True, exist_ok=True, mode=0o700)
    return ActionFixture(
        root=root,
        action_path=action_path,
        workspace=workspace,
        runner_temp=runner_temp,
        event_path=base / "event.json",
        prepare_output_path=base / "prepare-output.txt",
        output_path=base / "github-output.txt",
        installer_marker=base / "installer-ran.txt",
    )


def write_event(fixture: ActionFixture, base: str, head: str) -> None:
    payload = {"pull_request": {"base": {"sha": base}, "head": {"sha": head}}}
    fixture.event_path.write_text(json.dumps(payload), encoding="utf-8")

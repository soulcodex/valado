"""Release artifact and installed-product journeys through public CLI boundaries.

Set VALADO_TYPESCRIPT_ARTIFACT to one verified host archive for the optional host
test. Set VALADO_INSTALLED_CORE and VALADO_INSTALLED_VERSION for installed product
checks; they exercise only explicit installed inputs and never build or extract.
"""

from __future__ import annotations

import json
import os
import shutil
import subprocess
import tarfile
import tempfile
import unittest
from pathlib import Path

from release_typescript_archive import archive_identity, verify_typescript_archive
from test_release_fixtures import ROOT

ARTIFACT_ENV = "VALADO_TYPESCRIPT_ARTIFACT"
CORE_ENV = "VALADO_INSTALLED_CORE"
VERSION_ENV = "VALADO_INSTALLED_VERSION"
PRESERVED_ENV = (
    "PATH HOME TMPDIR XDG_CONFIG_HOME XDG_DATA_HOME GOCACHE GOENV GOFLAGS GOPATH "
    "GOPROXY GOROOT GOSUMDB GOTOOLCHAIN GOWORK"
).split()
TS_SELECTION = ("--adapter", "typescript", "--format", "json")
GO_SELECTION = ("--format", "json")
ALLOWED = """import { allowed } from "./allowed.js";

export const value = allowed;
"""
DENIED = """import { allowed } from "./allowed.js";
import { forbidden } from "./forbidden.js";

export const value = allowed + forbidden;
"""
TSX_ALLOWED = """import { allowed } from "./allowed.js";

export const view = <div>{allowed}</div>;
"""
TSX_DENIED = """import { allowed } from "./allowed.js";
import { forbidden } from "./forbidden.js";

export const view = <div>{allowed}{forbidden}</div>;
"""
GO_APP_ALLOWED = """package app

import "example.com/installed/internal/allowed"

func Run() string { return allowed.Value() }
"""
GO_APP_DENIED = """package app

import (
\t"example.com/installed/internal/allowed"
\t"example.com/installed/internal/forbidden"
)

func Run() string { return allowed.Value() + forbidden.Value() }
"""
GO_ALLOWED = 'package allowed\n\nfunc Value() string { return "allowed" }\n'
GO_FORBIDDEN = 'package forbidden\n\nfunc Value() string { return "forbidden" }\n'


def finding(rule: str, unit: str, component: str, dependency: str) -> dict[str, object]:
    return {
        "state": "violation",
        "code": "dependency-not-allowed",
        "rule": rule,
        "source": {"unit": unit, "component": component},
        "dependency": {"id": dependency, "kind": "project"},
    }


TS_FINDING = finding("main-deps", "src/main.ts", "main", "src/forbidden.ts")
TSX_FINDING = finding("main-deps", "src/main.tsx", "main", "src/forbidden.ts")
GO_FINDING = finding("app-deps", "internal/app", "app", "example.com/installed/internal/forbidden")


def policy(component: str, source: str, allowed: str, forbidden: str) -> str:
    return f"""apiVersion: valado.soulcodex.link/v1alpha1
components:
  {component}: {{ paths: ["{source}"] }}
  allowed: {{ paths: ["{allowed}"] }}
  forbidden: {{ paths: ["{forbidden}"] }}
rules:
  - id: {component}-deps
    from: {component}
    allow: {{ components: [allowed], kinds: [project] }}
  - id: allowed-deps
    from: allowed
    allow: {{ kinds: [standard-library] }}
  - id: forbidden-deps
    from: forbidden
    allow: {{ kinds: [standard-library] }}
limits: {{ max_findings: 10 }}
"""


def write(root: Path, relative: str, body: str) -> None:
    path = root / relative
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(body, encoding="utf-8")


def typescript_repository(root: Path, source: str, main: str, include: str) -> None:
    write(root, "package.json", '{"type":"module"}\n')
    write(
        root,
        "tsconfig.json",
        '{"compilerOptions":{"module":"node16","moduleResolution":"node16"},'
        f'"include":["{include}"]}}\n',
    )
    write(root, "valado.yaml", policy("main", source, "src/allowed.ts", "src/forbidden.ts"))
    write(root, source, main)
    write(root, "src/allowed.ts", "export const allowed = 1;\n")
    write(root, "src/forbidden.ts", "export const forbidden = 1;\n")


def go_repository(root: Path) -> None:
    write(root, "go.mod", "module example.com/installed\n\ngo 1.27.4\n")
    write(
        root,
        "valado.yaml",
        policy("app", "internal/app/**", "internal/allowed/**", "internal/forbidden/**"),
    )
    write(root, "internal/app/app.go", GO_APP_ALLOWED)
    write(root, "internal/allowed/allowed.go", GO_ALLOWED)
    write(root, "internal/forbidden/forbidden.go", GO_FORBIDDEN)


def extract_archive(archive: Path, family: Path) -> None:
    with tarfile.open(archive, mode="r:gz") as source:
        for member in source.getmembers():
            if not member.isfile():
                raise AssertionError(f"unexpected member: {member.name}")
            target = family / member.name
            target.parent.mkdir(parents=True, exist_ok=True)
            extracted = source.extractfile(member)
            if extracted is None:
                raise AssertionError(f"cannot read member: {member.name}")
            with extracted:
                target.write_bytes(extracted.read())
            target.chmod(0o755 if member.mode & 0o111 else 0o644)


def environment_from_owned_roots() -> dict[str, str]:
    environment = {name: os.environ[name] for name in PRESERVED_ENV if name in os.environ}
    environment.setdefault("TMPDIR", tempfile.gettempdir())
    return environment


def run(
    core: Path, cwd: Path, environment: dict[str, str], *arguments: str
) -> tuple[int, str, str]:
    process = subprocess.run(  # noqa: S603 - trusted installed core fixture
        [str(core), *arguments],
        cwd=cwd,
        env=environment,
        check=False,
        capture_output=True,
        text=True,
    )
    return process.returncode, process.stdout, process.stderr


class RealArtifactTests(unittest.TestCase):
    def test_host_archive_admits_through_public_cli(self) -> None:
        value = os.environ.get(ARTIFACT_ENV)
        if not value:
            raise unittest.SkipTest(f"{ARTIFACT_ENV} is not set")
        archive = Path(value)
        if not archive.is_file():
            raise unittest.SkipTest(f"{ARTIFACT_ENV} does not point to an archive")
        go = shutil.which("go")
        if go is None:
            raise unittest.SkipTest("Go 1.27.4 is required for the real artifact test")
        version, _ = archive_identity(archive)
        verify_typescript_archive(archive, version)
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            xdg = root / "xdg"
            family = xdg / "valado" / "tools" / "typescript" / "oxc-static-v2"
            family.mkdir(parents=True)
            extract_archive(archive, family)
            core = root / "valado"
            command = [go, "build", "-buildvcs=false", "-mod=readonly"]
            command.extend(
                ["-ldflags", f"-X main.version={version}", "-o", str(core), "./cmd/valado"]
            )
            build = subprocess.run(  # noqa: S603 - trusted repository Go build
                command, cwd=ROOT, check=False, capture_output=True, text=True
            )
            self.assertEqual(build.returncode, 0, build.stderr)
            repository = root / "repository"
            typescript_repository(repository, "src/main.ts", ALLOWED, "src/**/*.ts")
            environment = {
                "XDG_DATA_HOME": str(xdg),
                "PATH": os.environ.get("PATH", ""),
                "HOME": os.environ.get("HOME", ""),
                "TMPDIR": os.environ.get("TMPDIR", tempfile.gettempdir()),
            }
            self.assert_journey(
                core,
                repository,
                environment,
                (TS_SELECTION, "src/main.ts", DENIED, TS_FINDING),
            )

    def installed_core(self) -> Path:
        if CORE_ENV not in os.environ and VERSION_ENV not in os.environ:
            raise unittest.SkipTest(f"{CORE_ENV} is not set")
        if CORE_ENV not in os.environ:
            self.fail(f"{CORE_ENV} is required with {VERSION_ENV}")
        value = os.environ[CORE_ENV]
        core = Path(value)
        if not value or not core.is_file() or not os.access(core, os.X_OK):
            self.fail(f"{CORE_ENV} must name an executable installed core")
        expected = os.environ.get(VERSION_ENV)
        if not expected:
            self.fail(f"{VERSION_ENV} is required with {CORE_ENV}")
        status, stdout, stderr = run(core, core.parent, environment_from_owned_roots(), "--version")
        self.assertEqual((status, stderr), (0, ""))
        self.assertEqual(stdout, f"valado version {expected}\n")
        return core

    def assert_journey(
        self,
        core: Path,
        root: Path,
        environment: dict[str, str],
        journey: tuple[tuple[str, ...], str, str, dict[str, object]],
    ) -> None:
        selection, target, denied, expected = journey
        path = root / target
        allowed = path.read_text(encoding="utf-8")
        status, stdout, stderr = run(core, root, environment, "check", ".", *selection)
        self.assertEqual((status, stderr), (0, ""))
        self.assertEqual(json.loads(stdout)["result"], "pass")
        path.write_text(denied, encoding="utf-8")
        status, stdout, stderr = run(core, root, environment, "check", ".", *selection)
        self.assertEqual((status, stderr), (1, ""))
        result = json.loads(stdout)
        self.assertEqual(result["result"], "violation")
        findings = result["findings"]
        self.assertEqual(len(findings), 1)
        for key, value in expected.items():
            self.assertEqual(findings[0][key], value, key)
        path.write_text(allowed, encoding="utf-8")
        status, stdout, stderr = run(core, root, environment, "check", ".", *selection)
        self.assertEqual((status, stderr), (0, ""))
        self.assertEqual(json.loads(stdout)["result"], "pass")

    def test_installed_core_go_journey(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            go_repository(root)
            self.assert_journey(
                self.installed_core(),
                root,
                environment_from_owned_roots(),
                (GO_SELECTION, "internal/app/app.go", GO_APP_DENIED, GO_FINDING),
            )

    def test_installed_core_typescript_journeys(self) -> None:
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            core = self.installed_core()
            env = environment_from_owned_roots()
            cases = (
                ("typescript", "src/main.ts", ALLOWED, "src/**/*.ts", DENIED, TS_FINDING),
                ("tsx", "src/main.tsx", TSX_ALLOWED, "src/**/*.tsx", TSX_DENIED, TSX_FINDING),
            )
            for name, source, allowed, include, denied, expected in cases:
                repository = root / name
                typescript_repository(repository, source, allowed, include)
                journey = (TS_SELECTION, source, denied, expected)
                self.assert_journey(core, repository, env, journey)


if __name__ == "__main__":
    unittest.main()

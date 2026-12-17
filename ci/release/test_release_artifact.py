"""Optional real TypeScript collector artifact smoke through the public installed CLI boundary.

Set VALADO_TYPESCRIPT_ARTIFACT to one verified host archive. The test extracts only
into a temporary XDG family, builds the normal Go core at the same cohort
version, and runs public allow/deny/repair checks. It never installs for the
user or executes subject application code.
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
POLICY = """apiVersion: valado.soulcodex.link/v1alpha1
components:
  main:
    paths: ["src/main.ts"]
  allowed:
    paths: ["src/allowed.ts"]
  forbidden:
    paths: ["src/forbidden.ts"]
rules:
  - id: main-deps
    from: main
    allow:
      components: [allowed]
      kinds: [project]
  - id: allowed-deps
    from: allowed
    allow:
      kinds: [standard-library]
  - id: forbidden-deps
    from: forbidden
    allow:
      kinds: [standard-library]
limits: {max_findings: 10}
"""
ALLOWED = """import { allowed } from "./allowed.js";

export const value = allowed;
"""
DENIED = """import { allowed } from "./allowed.js";
import { forbidden } from "./forbidden.js";

export const value = allowed + forbidden;
"""


def write(root: Path, relative: str, body: str) -> None:
    path = root / relative
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(body, encoding="utf-8")


def fixture_repository(root: Path) -> None:
    write(root, "package.json", '{"type":"module"}\n')
    write(
        root,
        "tsconfig.json",
        '{"compilerOptions":{"module":"node16","moduleResolution":"node16"},'
        '"include":["src/**/*.ts"]}\n',
    )
    write(root, "valado.yaml", POLICY)
    write(root, "src/main.ts", ALLOWED)
    write(root, "src/allowed.ts", "export const allowed = 1;\n")
    write(root, "src/forbidden.ts", "export const forbidden = 1;\n")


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


def run(
    core: Path, cwd: Path, environment: dict[str, str], *arguments: str
) -> tuple[int, str, str]:
    process = subprocess.run(  # noqa: S603 - trusted built core fixture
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
            family = xdg / "valado" / "tools" / "typescript" / "oxc-static-v1"
            family.mkdir(parents=True)
            extract_archive(archive, family)
            core = root / "valado"
            build = subprocess.run(  # noqa: S603 - trusted repository Go build
                [
                    go,
                    "build",
                    "-buildvcs=false",
                    "-mod=readonly",
                    "-ldflags",
                    f"-X main.version={version}",
                    "-o",
                    str(core),
                    "./cmd/valado",
                ],
                cwd=ROOT,
                check=False,
                capture_output=True,
                text=True,
            )
            self.assertEqual(build.returncode, 0, build.stderr)
            repository = root / "repository"
            fixture_repository(repository)
            environment = {
                "XDG_DATA_HOME": str(xdg),
                "PATH": os.environ.get("PATH", ""),
                "HOME": os.environ.get("HOME", ""),
                "TMPDIR": os.environ.get("TMPDIR", tempfile.gettempdir()),
            }
            selection = ("--adapter", "typescript", "--format", "json")
            status, _, stderr = run(
                core, repository, environment, "config", "check", ".", *selection
            )
            self.assertEqual((status, stderr), (0, ""))
            status, stdout, stderr = run(core, repository, environment, "check", ".", *selection)
            self.assertEqual((status, stderr), (0, ""))
            self.assertEqual(json.loads(stdout)["result"], "pass")
            write(repository, "src/main.ts", DENIED)
            status, stdout, stderr = run(core, repository, environment, "check", ".", *selection)
            self.assertEqual((status, stderr), (1, ""))
            self.assertEqual(json.loads(stdout)["result"], "violation")
            write(repository, "src/main.ts", ALLOWED)
            status, stdout, stderr = run(core, repository, environment, "check", ".", *selection)
            self.assertEqual((status, stderr), (0, ""))
            self.assertEqual(json.loads(stdout)["result"], "pass")


if __name__ == "__main__":
    unittest.main()

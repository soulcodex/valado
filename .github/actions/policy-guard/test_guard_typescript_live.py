"""Opt-in installed-family Action agreement for the TypeScript guard."""

from __future__ import annotations

import hashlib
import os
import platform
import subprocess
import tempfile
import unittest
from pathlib import Path

from test_guard_support import (
    CLI_VERSION,
    REPOSITORY_ROOT,
    DriverSelection,
    RepositoryFixture,
    base_environment,
    build_cli,
    create_action_fixture,
    driver_environment,
    evidence_directory,
    native_context,
    read_outputs,
    run_driver,
    start_feature,
    write_event,
)

TS_MANIFEST = """apiVersion: valado.soulcodex.link/v1alpha1
components:
  main: { paths: ["src/main.ts"] }
  allowed: { paths: ["src/allowed.ts"] }
rules:
  - id: main-deps
    from: main
    allow: { components: [allowed], kinds: [project] }
  - id: allowed-deps
    from: allowed
    allow: { kinds: [project] }
limits: { max_findings: 10 }
"""
TS_MAIN = 'import { allowed } from "./allowed.js";\n\nexport const value = allowed;\n'
TS_MAIN_EDITED = "export const value = 2;\n"
TS_ALLOWED = "export const allowed = 1;\n"

TS_INSTALLER = """#!/bin/sh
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
[ "$adapter" = "typescript" ]
[ -n "${XDG_DATA_HOME:-}" ]
family="$XDG_DATA_HOME/valado/tools/typescript/oxc-static-v1"
mkdir -p "$bin_dir" "$family/bin"
cp "$VALADO_TEST_INSTALL_SOURCE" "$bin_dir/valado"
chmod 0755 "$bin_dir/valado"
cp "$VALADO_TEST_TS_COLLECTOR" "$family/bin/valado-typescript-collector"
chmod 0755 "$family/bin/valado-typescript-collector"
printf '%s\\n' "$VALADO_TEST_TS_PROFILE" > "$family/profile.json"
chmod 0600 "$family/profile.json"
"""


def target() -> tuple[str, str]:
    system = platform.system().lower()
    machine = platform.machine().lower()
    architecture = "arm64" if machine in {"arm64", "aarch64"} else "amd64"
    return system, architecture


def create_type_script_repository(base: Path) -> RepositoryFixture:
    root = base / "workspace"
    root.mkdir()
    repository = RepositoryFixture(root)
    repository.git("init", "-q", "-b", "main")
    repository.git("config", "user.email", "guard-action@example.invalid")
    repository.git("config", "user.name", "Guard Action Test")
    repository.write("package.json", '{"type":"module"}\n')
    repository.write(
        "tsconfig.json",
        '{"compilerOptions":{"module":"node16","moduleResolution":"node16"},'
        '"include":["src/**/*.ts"]}\n',
    )
    repository.write("valado.yaml", TS_MANIFEST)
    repository.write("src/main.ts", TS_MAIN)
    repository.write("src/allowed.ts", TS_ALLOWED)
    repository.commit("approved initial policy")
    return repository


@unittest.skipUnless(
    os.environ.get("VALADO_TEST_TS_COLLECTOR"),
    "VALADO_TEST_TS_COLLECTOR is not set",
)
class GuardDriverTypeScriptLiveTests(unittest.TestCase):
    def test_installed_family_action_matches_direct_guard(self) -> None:
        collector = Path(os.environ["VALADO_TEST_TS_COLLECTOR"])
        if not collector.is_file():
            self.fail("VALADO_TEST_TS_COLLECTOR must be a prepared file")
        lock = REPOSITORY_ROOT / "tools" / "typescript-collector" / "Cargo.lock"
        lock_sha = hashlib.sha256(lock.read_bytes()).hexdigest()
        executable_sha = hashlib.sha256(collector.read_bytes()).hexdigest()
        system, architecture = target()
        profile = (
            '{"schema":"valado-typescript-profile/v1",'
            '"protocol":"valado-typescript-facts/v1","profile":"oxc-static-v1",'
            f'"coreVersion":"{CLI_VERSION}","buildID":"valado-typescript-collector/0.1.0",'
            f'"lockSHA256":"{lock_sha}","target":{{"os":"{system}","arch":"{architecture}"}},'
            f'"executableSHA256":"{executable_sha}"}}'
        )

        temp = Path(self.enterContext(tempfile.TemporaryDirectory(prefix="valado-ts-action-")))
        binary = build_cli(temp / "valado")
        repository = create_type_script_repository(temp)
        base = start_feature(repository)
        repository.write("src/main.ts", TS_MAIN_EDITED)
        head = repository.commit("source edit")
        repository.checkout("main")
        candidate = repository.merge("feature")
        selection = DriverSelection(
            base,
            head,
            candidate,
            native_context(),
            adapter="typescript",
        )
        fixture = create_action_fixture(temp, repository.root, TS_INSTALLER)
        write_event(fixture, selection.base, selection.head)
        environment = driver_environment(
            fixture,
            selection,
            extra={
                "VALADO_TEST_INSTALL_SOURCE": str(binary),
                "VALADO_TEST_INSTALLER_MARKER": str(fixture.installer_marker),
                "VALADO_TEST_TS_COLLECTOR": str(collector),
                "VALADO_TEST_TS_PROFILE": profile,
            },
        )
        completed = run_driver(fixture, environment)
        self.assertEqual(0, completed.returncode, completed.stderr)
        evidence = evidence_directory(fixture)
        if evidence is None:
            self.fail("expected a retained evidence directory")
        result = (evidence / "guard-result.json").read_bytes()
        outputs = read_outputs(fixture)
        self.assertEqual("implementation", outputs.get("classification"))
        self.assertEqual("true", outputs.get("technical-ready"))
        self.assertEqual(str(evidence / "guard-result.json"), outputs.get("result-path"))

        xdg = evidence / "xdg"
        direct_environment = base_environment()
        direct_environment["XDG_DATA_HOME"] = str(xdg)
        direct = subprocess.run(  # noqa: S603 - trusted built CLI, structured argv, no shell
            [
                str(binary),
                "guard",
                str(repository.root),
                "--base",
                selection.base,
                "--candidate",
                selection.candidate,
                "--adapter",
                "typescript",
                "--format",
                "json",
                "--config",
                "valado.yaml",
            ],
            cwd=repository.root,
            env=direct_environment,
            capture_output=True,
            check=False,
        )
        self.assertEqual(0, direct.returncode, direct.stderr)
        self.assertEqual(direct.stdout, result)


if __name__ == "__main__":
    unittest.main()

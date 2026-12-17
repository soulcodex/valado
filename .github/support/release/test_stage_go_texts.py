"""Behavior tests for the captured Go text stager."""

from __future__ import annotations

import hashlib
import json
import shutil
import subprocess
import sys
import unittest
from pathlib import Path

from test_release_support import temporary_root

STAGER = Path(__file__).with_name("stage_go_texts.py")


def digest(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


class StageGoTextsTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = temporary_root(self)
        self.destination = self.root / "staged"
        self.go_env = self.root / "go-env.json"
        self.go_module = self.root / "go-module.json"
        placed = shutil.which("go")
        if placed is None:
            raise unittest.SkipTest("admitted Go toolchain is required")
        self.go = placed
        module = subprocess.run(  # noqa: S603 - local admitted Go toolchain
            [self.go, "list", "-m", "-json", "golang.org/x/mod"],
            check=False,
            capture_output=True,
            text=True,
        )
        environment = subprocess.run(  # noqa: S603 - local admitted Go toolchain
            [self.go, "env", "-json", "GOVERSION"],
            check=False,
            capture_output=True,
            text=True,
        )
        if module.returncode != 0 or environment.returncode != 0:
            raise unittest.SkipTest("admitted Go module cache is required")
        self.module = json.loads(module.stdout)
        self.go_env.write_text(environment.stdout, encoding="utf-8")
        self.go_module.write_text(module.stdout, encoding="utf-8")

    def run_stager(self) -> subprocess.CompletedProcess[str]:
        return subprocess.run(  # noqa: S603 - current interpreter runs repo stager
            [
                sys.executable,
                str(STAGER),
                "--go-env",
                str(self.go_env),
                "--go-module",
                str(self.go_module),
                "--destination",
                str(self.destination),
            ],
            check=False,
            capture_output=True,
            text=True,
        )

    def test_valid_metadata_stages_exact_texts(self) -> None:
        result = self.run_stager()
        self.assertEqual(result.returncode, 0, result.stderr)
        source = Path(self.module["Dir"])
        for name in ("LICENSE", "PATENTS"):
            self.assertEqual(
                digest(source / name),
                digest(self.destination / name),
            )
        self.assertEqual(
            sorted(path.name for path in self.destination.iterdir()),
            ["LICENSE", "PATENTS"],
        )

    def test_wrong_toolchain_fails_without_staging(self) -> None:
        self.go_env.write_text(json.dumps({"GOVERSION": "go1.26.0"}), encoding="utf-8")
        result = self.run_stager()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("go1.27.4", result.stderr)
        self.assertFalse(self.destination.exists())

    def test_alternate_module_version_stages_same_texts(self) -> None:
        module = dict(self.module)
        module["Version"] = "v0.42.0"
        self.go_module.write_text(json.dumps(module), encoding="utf-8")
        result = self.run_stager()
        self.assertEqual(result.returncode, 0, result.stderr)
        source = Path(self.module["Dir"])
        for name in ("LICENSE", "PATENTS"):
            self.assertEqual(
                digest(source / name),
                digest(self.destination / name),
            )
        self.assertEqual(
            sorted(path.name for path in self.destination.iterdir()),
            ["LICENSE", "PATENTS"],
        )

    def test_corrupt_text_fails_without_partial_destination(self) -> None:
        source = self.root / "module"
        source.mkdir()
        (source / "LICENSE").write_text("wrong license\n", encoding="utf-8")
        (source / "PATENTS").write_text("wrong patents\n", encoding="utf-8")
        module = dict(self.module)
        module["Dir"] = str(source)
        self.go_module.write_text(json.dumps(module), encoding="utf-8")
        result = self.run_stager()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("digest", result.stderr)
        self.assertFalse((self.destination / "PATENTS").exists())

    def test_missing_text_fails(self) -> None:
        source = self.root / "module"
        source.mkdir()
        (source / "LICENSE").write_bytes((Path(self.module["Dir"]) / "LICENSE").read_bytes())
        module = dict(self.module)
        module["Dir"] = str(source)
        self.go_module.write_text(json.dumps(module), encoding="utf-8")
        result = self.run_stager()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("PATENTS", result.stderr)
        self.assertFalse((self.destination / "LICENSE").exists())


if __name__ == "__main__":
    unittest.main()

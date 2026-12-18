"""Behavior tests for the captured Go text stager."""

from __future__ import annotations

import json
import shutil
import subprocess
import sys
import unittest
from pathlib import Path

from test_release_support import temporary_root

STAGER = Path(__file__).with_name("stage_go_texts.py")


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
                (source / name).read_bytes(),
                (self.destination / name).read_bytes(),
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
                (source / name).read_bytes(),
                (self.destination / name).read_bytes(),
            )
        self.assertEqual(
            sorted(path.name for path in self.destination.iterdir()),
            ["LICENSE", "PATENTS"],
        )

    def test_arbitrary_nonempty_texts_are_staged(self) -> None:
        source = self.root / "module"
        source.mkdir()
        texts = {
            "LICENSE": b"selected license text\n",
            "PATENTS": b"selected patents text\n",
        }
        for name, content in texts.items():
            (source / name).write_bytes(content)
        module = dict(self.module)
        module["Dir"] = str(source)
        self.go_module.write_text(json.dumps(module), encoding="utf-8")
        result = self.run_stager()
        self.assertEqual(result.returncode, 0, result.stderr)
        for name, content in texts.items():
            self.assertEqual((self.destination / name).read_bytes(), content)
        self.assertEqual(
            sorted(path.name for path in self.destination.iterdir()),
            ["LICENSE", "PATENTS"],
        )

    def test_empty_text_fails_without_partial_destination(self) -> None:
        source = self.root / "module"
        source.mkdir()
        (source / "LICENSE").write_text("selected license\n", encoding="utf-8")
        (source / "PATENTS").write_bytes(b"")
        module = dict(self.module)
        module["Dir"] = str(source)
        self.go_module.write_text(json.dumps(module), encoding="utf-8")
        result = self.run_stager()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("PATENTS", result.stderr)
        self.assertIn("empty", result.stderr)
        self.assertFalse(self.destination.exists())

    def test_symlink_text_fails_without_partial_destination(self) -> None:
        source = self.root / "module"
        source.mkdir()
        linked = self.root / "selected-license"
        linked.write_text("selected license\n", encoding="utf-8")
        (source / "LICENSE").symlink_to(linked)
        (source / "PATENTS").write_text("selected patents\n", encoding="utf-8")
        module = dict(self.module)
        module["Dir"] = str(source)
        self.go_module.write_text(json.dumps(module), encoding="utf-8")
        result = self.run_stager()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("LICENSE", result.stderr)
        self.assertIn("symlink", result.stderr)
        self.assertFalse(self.destination.exists())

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
        self.assertFalse(self.destination.exists())


if __name__ == "__main__":
    unittest.main()

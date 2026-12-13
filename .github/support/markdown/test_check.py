#!/usr/bin/env python3
"""Public CLI tests for the physical Markdown line checker."""

from __future__ import annotations

import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

CHECK = Path(__file__).resolve().with_name("check.py")
PINNED = "rumdl 0.3.5"
STALE_TOOL = """\
import json
import subprocess
import sys

REAL = {real!r}
args = sys.argv[1:]
if args == ["--version"]:
    print("rumdl 0.3.5")
elif args[:2] == ["experimental", "export-elements"]:
    done = subprocess.run([REAL, *args], capture_output=True, check=False)
    document = json.loads(done.stdout)
    document["source_hash"] = "0" * 64
    print(json.dumps(document))
    sys.exit(done.returncode)
else:
    completed = subprocess.run([REAL, *args], input=sys.stdin.buffer.read(), check=False)
    sys.exit(completed.returncode)
"""
WRONG_TOOL = """\
import sys

if sys.argv[1:] == ["--version"]:
    print("rumdl 0.3.4")
    sys.exit(0)
sys.exit(3)
"""
MALFORMED_TOOL = """\
import sys

if sys.argv[1:] == ["--version"]:
    print("rumdl 0.3.5")
    sys.exit(0)
if sys.argv[1:3] == ["experimental", "export-elements"]:
    print("{")
    sys.exit(0)
sys.exit(3)
"""
ERROR_TOOL = """\
import sys

if sys.argv[1:] == ["--version"]:
    print("rumdl 0.3.5")
    sys.exit(0)
print("simulated export failure", file=sys.stderr)
sys.exit(2)
"""
FAILED_VERSION_TOOL = """\
import subprocess
import sys

REAL = {real!r}
args = sys.argv[1:]
if args == ["--version"]:
    print("rumdl 0.3.5")
    sys.exit(2)
if args[:2] == ["experimental", "export-elements"]:
    completed = subprocess.run([REAL, *args], check=False)
else:
    completed = subprocess.run([REAL, *args], input=sys.stdin.buffer.read(), check=False)
sys.exit(completed.returncode)
"""


def installed_tool() -> str:
    tool = shutil.which("rumdl")
    if tool is None:
        raise RuntimeError(f"{PINNED} is required for the checker tests")
    return tool


def setUpModule() -> None:
    version = subprocess.run(  # noqa: S603 - pinned rumdl, structured argv
        [installed_tool(), "--version"], capture_output=True, check=False
    )
    if (
        version.stdout.decode("utf-8", errors="replace").strip() != PINNED
        or version.returncode != 0
    ):
        raise RuntimeError(f"expected {PINNED} from rumdl --version")


def body(count: int, *, newline: str = "\n", final: bool = True) -> str:
    text = newline.join(["line"] * count)
    return text + (newline if final else "")


def invoke(files: list[Path], path: str | None = None) -> subprocess.CompletedProcess[bytes]:
    environment = os.environ.copy()
    if path is not None:
        environment["PATH"] = path
    return subprocess.run(  # noqa: S603 - current interpreter runs the repository checker
        [sys.executable, str(CHECK), *(str(item) for item in files)],
        capture_output=True,
        env=environment,
        check=False,
    )


def fake_path(root: Path, script: str) -> str:
    tool = root / "rumdl"
    tool.write_text(f"#!/usr/bin/env python3\n{script}", encoding="utf-8")
    tool.chmod(0o755)
    return f"{root}{os.pathsep}{os.environ.get('PATH', '')}"


class CheckerTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.root)

    def file(self, name: str, text: str) -> Path:
        path = self.root / name
        path.write_bytes(text.encode("utf-8"))
        return path

    def test_cap_accepts_349_and_350(self) -> None:
        for count in (349, 350):
            with self.subTest(count=count):
                result = invoke([self.file(f"ok-{count}.md", body(count))])
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertEqual(result.stdout, b"")

    def test_cap_rejects_351_at_first_excess_line(self) -> None:
        document = self.file("long.md", body(351))
        original = document.read_bytes()
        result = invoke([document])
        self.assertEqual(result.returncode, 1, result.stderr)
        expected = (
            f"{document}:351:1: [valado/max-file-lines] "
            "File has 351 physical lines. Maximum is 350.\n"
        )
        self.assertEqual(result.stdout.decode("utf-8"), expected)
        self.assertEqual(document.read_bytes(), original)

    def test_physical_counts_include_blanks_comments_and_fences(self) -> None:
        content = "\n".join(["<!-- note -->", "```text", *[""] * 347, "code", "```"]) + "\n"
        result = invoke([self.file("fenced.md", content)])
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertIn("File has 351 physical lines.", result.stdout.decode("utf-8"))

    def test_crlf_and_unterminated_final_line(self) -> None:
        crlf = self.file("crlf.md", body(351, newline="\r\n"))
        result = invoke([crlf])
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertIn(f"{crlf}:351:1: [valado/max-file-lines]", result.stdout.decode("utf-8"))
        unterminated = self.file("unterminated.md", body(350, final=False))
        self.assertEqual(invoke([unterminated]).returncode, 0)
        final_only = self.file("final.md", "\n".join(["line"] * 350) + "\nextra")
        self.assertEqual(invoke([final_only]).returncode, 1)

    def test_utf8_byte_offset_keeps_line_351(self) -> None:
        document = self.file("utf8.md", "\n".join(["é" * 5] * 350) + "\nextra")
        result = invoke([document])
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertIn(f"{document}:351:1: [valado/max-file-lines]", result.stdout.decode("utf-8"))

    def test_path_with_spaces(self) -> None:
        document = self.file("with space.md", body(351))
        result = invoke([document])
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertTrue(result.stdout.decode("utf-8").startswith(f"{document}:351:1:"))

    def test_multiple_files_report_only_findings(self) -> None:
        clean = self.file("clean.md", body(350))
        long = self.file("long.md", body(351))
        result = invoke([clean, long])
        self.assertEqual(result.returncode, 1, result.stderr)
        text = result.stdout.decode("utf-8")
        self.assertIn(str(long), text)
        self.assertNotIn(str(clean), text)

    def test_failure_outranks_findings(self) -> None:
        long = self.file("long.md", body(351))
        result = invoke([long, self.root / "absent.md"])
        self.assertEqual(result.returncode, 2)
        self.assertIn(str(long), result.stdout.decode("utf-8"))
        self.assertIn("absent.md", result.stderr.decode("utf-8"))
        self.assertNotIn(b"Traceback", result.stderr)

    def test_missing_tool_fails_closed(self) -> None:
        empty = self.root / "empty"
        empty.mkdir()
        result = invoke([self.file("doc.md", body(1))], path=str(empty))
        self.assertEqual(result.returncode, 2)
        self.assertIn("not available", result.stderr.decode("utf-8"))
        self.assertNotIn(b"Traceback", result.stderr)

    def test_wrong_tool_version_fails_closed(self) -> None:
        result = invoke([self.file("doc.md", "text\n")], path=fake_path(self.root, WRONG_TOOL))
        self.assertEqual(result.returncode, 2)
        self.assertIn("expected rumdl 0.3.5", result.stderr.decode("utf-8"))

    def test_malformed_export_fails_closed(self) -> None:
        result = invoke([self.file("doc.md", "text\n")], path=fake_path(self.root, MALFORMED_TOOL))
        self.assertEqual(result.returncode, 2)
        self.assertIn("malformed export", result.stderr.decode("utf-8"))

    def test_export_tool_error_fails_closed(self) -> None:
        result = invoke([self.file("doc.md", "text\n")], path=fake_path(self.root, ERROR_TOOL))
        self.assertEqual(result.returncode, 2)
        self.assertIn("simulated export failure", result.stderr.decode("utf-8"))

    def test_failed_version_probe_fails_closed(self) -> None:
        document = self.file("clean.md", "text\n")
        script = FAILED_VERSION_TOOL.format(real=installed_tool())
        result = invoke([document], path=fake_path(self.root, script))
        self.assertEqual(result.returncode, 2)
        self.assertEqual(result.stdout, b"")
        self.assertNotIn(b"Traceback", result.stderr)

    def test_invalid_utf8_input_fails_closed(self) -> None:
        document = self.root / "invalid.md"
        document.write_bytes(b"line\n\xff\n")
        result = invoke([document])
        self.assertEqual(result.returncode, 2)
        self.assertNotIn(b"Traceback", result.stderr)

    def test_stale_source_hash_fails_even_when_clean(self) -> None:
        document = self.file("clean.md", "text\n")
        script = STALE_TOOL.format(real=installed_tool())
        result = invoke([document], path=fake_path(self.root, script))
        self.assertEqual(result.returncode, 2)
        self.assertEqual(result.stdout, b"")
        self.assertIn("hash mismatch", result.stderr.decode("utf-8"))


if __name__ == "__main__":
    unittest.main()

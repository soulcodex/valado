"""Shared fixtures for native installer behavior tests."""

from __future__ import annotations

import os
import re
import shutil
import subprocess
import tarfile
import tempfile
import unittest
from dataclasses import dataclass
from io import BytesIO
from pathlib import Path

from test_release_support import file_digest

ROOT = Path(__file__).resolve().parents[2]
INSTALL = ROOT / "install.sh"
REAL_GPG = shutil.which("gpg")

TARGETS = ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64")
DEFAULT_VERSION_PATTERN = re.compile(
    r'^DEFAULT_VERSION="(?P<version>v[0-9]+\.[0-9]+\.[0-9]+)"', re.MULTILINE
)


FAKE_CURL = """\
#!/bin/sh
output=
url=
while [ "$#" -gt 0 ]; do
  case $1 in
    --output|-o)
      output=$2
      shift 2
      ;;
    http*)
      url=$1
      shift
      ;;
    *)
      shift
      ;;
  esac
done
[ -n "$output" ] && [ -n "$url" ] || exit 2
if [ -n "${FAKE_CURL_LOG:-}" ]; then
  printf '%s\\n' "$url" >>"$FAKE_CURL_LOG"
fi
name=${url##*/}
source=$FAKE_CURL_DIR/$name
[ -f "$source" ] || exit 22
cp "$source" "$output"
"""

FAKE_UNAME = """\
#!/bin/sh
case $1 in
  -s)
    printf '%s\\n' "${FAKE_UNAME_S:-Darwin}"
    ;;
  -m)
    printf '%s\\n' "${FAKE_UNAME_M:-arm64}"
    ;;
  *)
    exit 1
    ;;
esac
"""

FAKE_GPG = """\
#!/usr/bin/env python3
import os
import sys

args = sys.argv[1:]
if "--verify" in args:
    with open(os.environ["FAKE_GPG_STATUS"], encoding="utf-8") as fixture:
        sys.stdout.write(fixture.read())
    sys.exit(int(os.environ.get("FAKE_GPG_EXIT", "0")))
real = os.environ["REAL_GPG"]
os.execv(real, [real, *args])
"""

BASE_TOOLS = (
    "awk",
    "tr",
    "wc",
    "mktemp",
    "mkdir",
    "mv",
    "chmod",
    "rm",
    "tar",
    "gzip",
    "cp",
    "stat",
)


@dataclass(frozen=True)
class TarEntry:
    name: str
    kind: str = "file"
    data: bytes = b""
    linkname: str = ""


def make_archive(entries: list[TarEntry]) -> bytes:
    buffer = BytesIO()
    with tarfile.open(fileobj=buffer, mode="w:gz") as archive:
        for entry in entries:
            info = tarfile.TarInfo(entry.name)
            info.mode = 0o755
            if entry.kind == "file":
                info.size = len(entry.data)
                archive.addfile(info, BytesIO(entry.data))
            elif entry.kind == "symlink":
                info.type = tarfile.SYMTYPE
                info.linkname = entry.linkname
                archive.addfile(info)
            elif entry.kind == "hardlink":
                info.type = tarfile.LNKTYPE
                info.linkname = entry.linkname
                archive.addfile(info)
            elif entry.kind == "directory":
                info.type = tarfile.DIRTYPE
                archive.addfile(info)
            else:
                raise ValueError(f"unknown tar entry kind: {entry.kind}")
    return buffer.getvalue()


def read_default_version() -> str:
    match = DEFAULT_VERSION_PATTERN.search(INSTALL.read_text(encoding="utf-8"))
    if match is None:
        raise AssertionError("install.sh does not declare a release-please version marker")
    return match.group("version")


class InstallerTestSupport(unittest.TestCase):
    def setUp(self) -> None:
        self.temporary = tempfile.TemporaryDirectory()
        self.root = Path(self.temporary.name)
        self.fake_bin = self.root / "fake-bin"
        self.fake_bin.mkdir()
        self.fixtures = self.root / "fixtures"
        self.fixtures.mkdir()
        self.home = self.root / "home"
        self.home.mkdir()
        self.tmp = self.root / "tmp"
        self.tmp.mkdir()
        self.curl_log = self.root / "curl.log"
        self.install_script = INSTALL
        self.default_version = read_default_version()
        self.rc_files = {name: f"sentinel {name}\n" for name in (".bashrc", ".profile", ".zshrc")}
        for name, content in self.rc_files.items():
            (self.home / name).write_text(content, encoding="utf-8")
        self.write_executable(self.fake_bin / "curl", FAKE_CURL)
        self.write_executable(self.fake_bin / "uname", FAKE_UNAME)

    def tearDown(self) -> None:
        self.temporary.cleanup()

    def write_executable(self, path: Path, content: str) -> None:
        path.write_text(content, encoding="utf-8")
        path.chmod(0o755)

    def environment(self, **overrides: str) -> dict[str, str]:
        environment = dict(os.environ)
        environment["PATH"] = f"{self.fake_bin}{os.pathsep}{environment['PATH']}"
        environment["HOME"] = str(self.home)
        environment["TMPDIR"] = str(self.tmp)
        environment["FAKE_CURL_DIR"] = str(self.fixtures)
        environment["FAKE_CURL_LOG"] = str(self.curl_log)
        environment["FAKE_UNAME_S"] = "Darwin"
        environment["FAKE_UNAME_M"] = "arm64"
        environment["GNUPGHOME"] = str(self.root / "unused-gpg-home")
        environment["REAL_GPG"] = REAL_GPG or ""
        environment.update(overrides)
        return environment

    def run_install(
        self,
        *arguments: str,
        script: Path | None = None,
        environment: dict[str, str] | None = None,
        **overrides: str,
    ) -> subprocess.CompletedProcess[str]:
        selected_environment = (
            environment if environment is not None else self.environment(**overrides)
        )
        return subprocess.run(  # noqa: S603 - /bin/sh runs repo/test-owned installer
            ["/bin/sh", str(script or self.install_script), *arguments],
            cwd=self.root,
            env=selected_environment,
            check=False,
            capture_output=True,
            text=True,
        )

    def archive_name(self, version: str, target: str) -> str:
        return f"valado_{version.removeprefix('v')}_{target}.tar.gz"

    def write_fixture(self, name: str, content: bytes) -> None:
        (self.fixtures / name).write_bytes(content)

    def manifest_lines(self, version: str) -> list[str]:
        return [
            f"{file_digest(self.fixtures / self.archive_name(version, target))}  "
            f"{self.archive_name(version, target)}"
            for target in TARGETS
        ]

    def write_manifest_lines(self, lines: list[str]) -> None:
        (self.fixtures / "SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="utf-8")

    def make_release(self, version: str) -> dict[str, bytes]:
        contents: dict[str, bytes] = {}
        for target in TARGETS:
            content = f"binary:{version}:{target}\n".encode()
            contents[target] = content
            self.write_fixture(
                self.archive_name(version, target),
                make_archive([TarEntry("valado", data=content)]),
            )
        self.write_manifest_lines(self.manifest_lines(version))
        return contents

    def set_selected_archive(self, version: str, target: str, content: bytes) -> None:
        self.write_fixture(self.archive_name(version, target), content)
        self.write_manifest_lines(self.manifest_lines(version))

    def bin_dir(self) -> Path:
        return self.home / ".local" / "bin"

    def destination(self, bin_dir: Path | None = None) -> Path:
        return (bin_dir or self.bin_dir()) / "valado"

    def curl_lines(self) -> list[str]:
        if not self.curl_log.exists():
            return []
        return self.curl_log.read_text(encoding="utf-8").splitlines()

    def reset_curl_log(self) -> None:
        self.curl_log.unlink(missing_ok=True)

    def assert_no_curl(self) -> None:
        self.assertEqual(self.curl_lines(), [])

    def assert_clean(self, bin_dir: Path | None = None) -> None:
        selected_bin = bin_dir or self.bin_dir()
        self.assertEqual(list(self.tmp.glob("valado-install.*")), [])
        self.assertEqual(list(selected_bin.glob(".valado-install.*")), [])
        for name, content in self.rc_files.items():
            self.assertEqual((self.home / name).read_text(encoding="utf-8"), content)

    def assert_failed(
        self,
        result: subprocess.CompletedProcess[str],
        message: str | None = None,
    ) -> None:
        self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
        if message is not None:
            self.assertIn(message, result.stderr)
        self.assertEqual(list(self.tmp.glob("valado-install.*")), [])

    def assert_not_installed(self, bin_dir: Path | None = None) -> None:
        self.assertFalse(self.destination(bin_dir).exists())

    def restricted_environment(
        self,
        name: str,
        tools: tuple[str, ...],
        *,
        include_curl: bool = True,
    ) -> dict[str, str]:
        directory = self.root / name
        directory.mkdir()
        for tool in tools:
            source = shutil.which(tool)
            if source is None:
                raise unittest.SkipTest(f"{tool} is required for this test")
            (directory / tool).symlink_to(source)
        if include_curl:
            (directory / "curl").symlink_to(self.fake_bin / "curl")
        (directory / "uname").symlink_to(self.fake_bin / "uname")
        environment = self.environment()
        environment["PATH"] = str(directory)
        return environment

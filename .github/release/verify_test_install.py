"""Behavior tests for the repository-root native installer."""

from __future__ import annotations

import hashlib
import os
import re
import shutil
import stat
import subprocess
import tarfile
import tempfile
import unittest
from dataclasses import dataclass
from io import BytesIO
from pathlib import Path

from release_test_support import PUBLIC_KEY, file_digest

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


@dataclass(frozen=True)
class TestKey:
    primary: str
    subkey: str
    certificate: bytes
    digest: str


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


def require_real_gpg() -> str:
    if REAL_GPG is None:
        raise unittest.SkipTest("gpg is required for installer signature tests")
    return REAL_GPG


def gpg_environment(home: Path) -> dict[str, str]:
    environment = dict(os.environ)
    environment["GNUPGHOME"] = str(home)
    environment.pop("GPG_AGENT_INFO", None)
    return environment


def run_gpg(home: Path, *arguments: str) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        [
            require_real_gpg(),
            "--homedir",
            str(home),
            "--batch",
            "--pinentry-mode",
            "loopback",
            "--passphrase",
            "",
            *arguments,
        ],
        check=False,
        capture_output=True,
        text=True,
        env=gpg_environment(home),
    )


def gpg_fingerprints(home: Path, key: str) -> tuple[str, str]:
    result = run_gpg(home, "--with-colons", "--list-keys", key)
    if result.returncode != 0:
        raise RuntimeError(result.stderr)
    primary = ""
    subkey = ""
    current = ""
    for line in result.stdout.splitlines():
        fields = line.split(":")
        if fields[0] in ("pub", "sec"):
            current = "primary"
        elif fields[0] in ("sub", "ssb"):
            current = "sub"
        elif fields[0] == "fpr" and len(fields) > 9:
            if current == "primary" and not primary:
                primary = fields[9]
            elif current == "sub" and not subkey:
                subkey = fields[9]
    if not primary:
        raise RuntimeError("generated test key has no primary fingerprint")
    return primary, subkey


def generate_test_key(home: Path, uid: str, *, signing: bool) -> TestKey:
    result = run_gpg(home, "--quick-generate-key", uid, "ed25519", "cert", "0")
    if result.returncode != 0:
        raise RuntimeError(result.stderr)
    primary, _ = gpg_fingerprints(home, uid)
    if signing:
        result = run_gpg(home, "--quick-add-key", primary, "ed25519", "sign", "0")
        if result.returncode != 0:
            raise RuntimeError(result.stderr)
    primary, subkey = gpg_fingerprints(home, primary)
    exported = subprocess.run(
        [
            require_real_gpg(),
            "--homedir",
            str(home),
            "--batch",
            "--armor",
            "--export",
            primary,
        ],
        check=False,
        capture_output=True,
        env=gpg_environment(home),
    )
    if exported.returncode != 0 or not exported.stdout:
        raise RuntimeError("cannot export generated test key")
    if signing and not subkey:
        raise RuntimeError("generated test key has no signing subkey")
    return TestKey(
        primary=primary,
        subkey=subkey,
        certificate=exported.stdout,
        digest=hashlib.sha256(exported.stdout).hexdigest(),
    )


def valid_status(subkey: str, primary: str) -> str:
    return (
        "[GNUPG:] NEWSIG\n"
        "[GNUPG:] KEY_CONSIDERED "
        f"{primary} 0\n"
        "[GNUPG:] GOODSIG A23DAFF82D91392D Installer Test\n"
        f"[GNUPG:] VALIDSIG {subkey} 2026-11-28 1795899189 0 4 0 22 10 00 {primary}\n"
        "[GNUPG:] TRUST_UNDEFINED 0 pgp\n"
    )


def read_default_version() -> str:
    match = DEFAULT_VERSION_PATTERN.search(INSTALL.read_text(encoding="utf-8"))
    if match is None:
        raise AssertionError("install.sh does not declare a release-please version marker")
    return match.group("version")


def install_constant(name: str) -> str:
    match = re.search(rf'^{name}="([^"]+)"', INSTALL.read_text(encoding="utf-8"), re.MULTILINE)
    if match is None:
        raise AssertionError(f"install.sh does not declare {name}")
    return match.group(1)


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
        self.rc_files = {
            name: f"sentinel {name}\n"
            for name in (".bashrc", ".profile", ".zshrc")
        }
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
        return subprocess.run(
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


class InstallTests(InstallerTestSupport):
    def test_help_documents_trust_root_and_options(self) -> None:
        result = self.run_install("--help")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("--strict-signature", result.stdout)
        self.assertIn("--bin-dir", result.stdout)
        self.assertIn(self.default_version, result.stdout)
        self.assertIn("trust root", result.stdout)
        self.assertIn("do not authenticate", result.stdout)
        self.assert_no_curl()

    def test_default_install_verifies_checksum_only(self) -> None:
        self.make_release(self.default_version)
        result = self.run_install()
        self.assertEqual(result.returncode, 0, result.stderr)

        destination = self.destination()
        self.assertEqual(
            destination.read_bytes(),
            f"binary:{self.default_version}:darwin_arm64\n".encode(),
        )
        self.assertTrue(destination.stat().st_mode & stat.S_IXUSR)
        self.assertEqual(
            self.curl_lines(),
            [
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/SHA256SUMS",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/"
                f"{self.archive_name(self.default_version, 'darwin_arm64')}",
            ],
        )
        self.assertNotIn("public.asc", "\n".join(self.curl_lines()))
        self.assertNotIn("SHA256SUMS.sig", "\n".join(self.curl_lines()))
        self.assertIn("checksum verified", result.stdout)
        self.assertNotIn("signature verified", result.stdout)
        self.assert_clean()

    def test_explicit_version_and_custom_bin_dir(self) -> None:
        version = "v9.8.7"
        self.make_release(version)
        bin_dir = self.root / "custom" / "bin"
        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            self.destination(bin_dir).read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )
        self.assertIn(
            f"https://github.com/soulcodex/valado/releases/download/{version}/"
            f"{self.archive_name(version, 'darwin_arm64')}",
            self.curl_lines(),
        )
        self.assert_clean(bin_dir)

    def test_platform_mapping(self) -> None:
        version = self.default_version
        self.make_release(version)
        cases = (
            ("Darwin", "x86_64", "darwin_amd64"),
            ("Darwin", "arm64", "darwin_arm64"),
            ("Linux", "amd64", "linux_amd64"),
            ("Linux", "aarch64", "linux_arm64"),
        )
        for index, (system, machine, target) in enumerate(cases):
            with self.subTest(system=system, machine=machine):
                bin_dir = self.root / f"mapping-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                    FAKE_UNAME_S=system,
                    FAKE_UNAME_M=machine,
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertEqual(
                    self.destination(bin_dir).read_bytes(),
                    f"binary:{version}:{target}\n".encode(),
                )

    def test_unknown_platform_fails_before_download(self) -> None:
        for system, machine in (("FreeBSD", "amd64"), ("Linux", "riscv64")):
            with self.subTest(system=system, machine=machine):
                result = self.run_install(
                    FAKE_UNAME_S=system,
                    FAKE_UNAME_M=machine,
                )
                self.assert_failed(result, "unsupported")
                self.assert_no_curl()
                self.assert_not_installed()

    def test_invalid_versions_fail_before_download(self) -> None:
        versions = (
            "0.1.0",
            "v0.1",
            "v0.1.0.0",
            "v0.1.0-rc1",
            "v0.1.0 ",
            "v1.2.3/../../evil",
            "v1..2",
            "",
        )
        for version in versions:
            with self.subTest(version=version):
                result = self.run_install("--version", version)
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertIn("version must be a vX.Y.Z", result.stderr)
                self.assert_no_curl()
                self.assert_not_installed()

    def test_invalid_invocations_use_usage_status(self) -> None:
        cases = (
            ("--version",),
            ("--bin-dir",),
            ("--unknown",),
            ("unexpected",),
        )
        for arguments in cases:
            with self.subTest(arguments=arguments):
                result = self.run_install(*arguments)
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assert_no_curl()

    def test_checksum_mismatch_fails_and_preserves_existing(self) -> None:
        version = self.default_version
        self.make_release(version)
        lines = self.manifest_lines(version)
        lines[1] = f"{'0' * 64}  {self.archive_name(version, 'darwin_arm64')}"
        self.write_manifest_lines(lines)
        bin_dir = self.root / "existing"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")

        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
            "--force",
        )
        self.assert_failed(result, "checksum mismatch")
        self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")
        self.assert_clean(bin_dir)

    def test_manifest_shape_failures(self) -> None:
        version = self.default_version
        self.make_release(version)
        base_lines = self.manifest_lines(version)

        cases: dict[str, list[str]] = {
            "missing-selected": [
                base_lines[0],
                base_lines[0],
                base_lines[2],
                base_lines[3],
            ],
            "duplicate-selected": [
                base_lines[0],
                base_lines[1],
                base_lines[1],
                base_lines[3],
            ],
            "extra-entry": [*base_lines, base_lines[0]],
            "short-digest": [
                f"{'a' * 63}  {self.archive_name(version, 'darwin_amd64')}",
                *base_lines[1:],
            ],
            "uppercase-digest": [
                f"{base_lines[0][:64].upper()}  "
                f"{self.archive_name(version, 'darwin_amd64')}",
                *base_lines[1:],
            ],
            "single-space": [base_lines[0].replace("  ", " "), *base_lines[1:]],
            "three-spaces": [base_lines[0].replace("  ", "   "), *base_lines[1:]],
            "unexpected-name": [
                base_lines[0].replace(
                    self.archive_name(version, "darwin_amd64"), "evil.tar.gz"
                ),
                *base_lines[1:],
            ],
            "three-lines": base_lines[:3],
            "no-lines": [],
        }

        for index, (name, lines) in enumerate(cases.items()):
            with self.subTest(case=name):
                self.reset_curl_log()
                self.write_manifest_lines(lines)
                bin_dir = self.root / f"manifest-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                )
                self.assert_failed(result, "checksum manifest")
                self.assert_not_installed(bin_dir)
                self.assert_clean(bin_dir)

    def test_manifest_nul_byte_fails(self) -> None:
        version = self.default_version
        self.make_release(version)
        content = (self.fixtures / "SHA256SUMS").read_bytes().replace(b"  ", b"\x00\x00", 1)
        (self.fixtures / "SHA256SUMS").write_bytes(content)
        result = self.run_install("--version", version)
        self.assert_failed(result, "NUL")
        self.assert_not_installed()

    def test_missing_manifest_and_archive_fail(self) -> None:
        version = self.default_version
        self.make_release(version)
        (self.fixtures / "SHA256SUMS").unlink()
        result = self.run_install("--version", version)
        self.assert_failed(result, "download failed")
        self.assert_not_installed()

        self.reset_curl_log()
        self.make_release(version)
        (self.fixtures / self.archive_name(version, "darwin_arm64")).unlink()
        result = self.run_install("--version", version)
        self.assert_failed(result, "download failed")
        self.assert_not_installed()

    def test_archive_extraction_failures(self) -> None:
        version = self.default_version
        self.make_release(version)
        valid = (self.fixtures / self.archive_name(version, "darwin_arm64")).read_bytes()
        cases = {
            "corrupt": b"not a tar archive",
            "truncated": valid[: len(valid) // 2],
            "symlink": make_archive(
                [TarEntry("valado", kind="symlink", linkname="/etc/passwd")]
            ),
            "hardlink": make_archive(
                [
                    TarEntry("target", data=b"target"),
                    TarEntry("valado", kind="hardlink", linkname="target"),
                ]
            ),
            "directory": make_archive([TarEntry("valado", kind="directory")]),
            "duplicate": make_archive(
                [
                    TarEntry("valado", data=b"one"),
                    TarEntry("valado", data=b"two"),
                ]
            ),
            "missing-member": make_archive([TarEntry("LICENSE", data=b"license")]),
        }
        for index, (name, content) in enumerate(cases.items()):
            with self.subTest(case=name):
                self.set_selected_archive(version, "darwin_arm64", content)
                bin_dir = self.root / f"archive-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                )
                self.assert_failed(result)
                self.assert_not_installed(bin_dir)
                self.assert_clean(bin_dir)

    def test_archive_extra_entries_are_not_extracted(self) -> None:
        version = self.default_version
        self.make_release(version)
        escaped = self.root / "escaped"
        content = make_archive(
            [
                TarEntry("valado", data=b"safe binary\n"),
                TarEntry(str(escaped), data=b"evil"),
                TarEntry("../relative-escape", data=b"evil"),
            ]
        )
        self.set_selected_archive(version, "darwin_arm64", content)
        result = self.run_install("--version", version)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertFalse(escaped.exists())
        self.assertEqual(self.destination().read_bytes(), b"safe binary\n")
        self.assert_clean()

    def test_existing_destination_requires_force(self) -> None:
        version = self.default_version
        self.make_release(version)
        bin_dir = self.root / "collision"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")

        result = self.run_install("--version", version, "--bin-dir", str(bin_dir))
        self.assert_failed(result, "use --force")
        self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")

        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
            "--force",
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            destination.read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )
        self.assert_clean(bin_dir)

    def test_force_does_not_replace_a_destination_directory(self) -> None:
        version = self.default_version
        self.make_release(version)
        bin_dir = self.root / "directory-collision"
        bin_dir.mkdir()
        target = self.root / "directory-target"
        target.mkdir()
        destination = self.destination(bin_dir)
        destination.symlink_to(target, target_is_directory=True)

        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
            "--force",
        )
        self.assert_failed(result, "destination is a directory")
        self.assertTrue(destination.is_symlink())
        self.assertEqual(list(target.iterdir()), [])
        self.assert_clean(bin_dir)

    def test_failed_force_replacement_preserves_existing(self) -> None:
        version = self.default_version
        self.make_release(version)
        self.set_selected_archive(version, "darwin_arm64", b"corrupt archive")
        bin_dir = self.root / "preserve"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")

        result = self.run_install(
            "--version",
            version,
            "--bin-dir",
            str(bin_dir),
            "--force",
        )
        self.assert_failed(result)
        self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")
        self.assert_clean(bin_dir)

    def test_unwritable_bin_directory_fails(self) -> None:
        if hasattr(os, "geteuid") and os.geteuid() == 0:
            raise unittest.SkipTest("root bypasses directory permissions")
        version = self.default_version
        self.make_release(version)
        bin_dir = self.root / "readonly"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")
        bin_dir.chmod(0o555)
        try:
            result = self.run_install(
                "--version",
                version,
                "--bin-dir",
                str(bin_dir),
                "--force",
            )
            self.assert_failed(result)
            self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")
            self.assertEqual(list(bin_dir.glob(".valado-install.*")), [])
        finally:
            bin_dir.chmod(0o755)
        self.assert_clean(bin_dir)

    def test_install_does_not_execute_the_binary(self) -> None:
        version = self.default_version
        self.make_release(version)
        marker = self.home / "executed"
        content = f'#!/bin/sh\nprintf executed > "{marker}"\n'.encode()
        self.set_selected_archive(
            version,
            "darwin_arm64",
            make_archive([TarEntry("valado", data=content)]),
        )
        result = self.run_install("--version", version)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertFalse(marker.exists())

    def test_missing_required_tools(self) -> None:
        version = self.default_version
        self.make_release(version)
        cases = (
            ("no-awk", tuple(tool for tool in BASE_TOOLS if tool != "awk"), True),
            ("no-curl", BASE_TOOLS, False),
            ("no-mktemp", tuple(tool for tool in BASE_TOOLS if tool != "mktemp"), True),
            ("no-tar", tuple(tool for tool in BASE_TOOLS if tool != "tar"), True),
        )
        for index, (name, tools, include_curl) in enumerate(cases):
            with self.subTest(case=name):
                environment = self.restricted_environment(
                    f"{name}-{index}",
                    tools,
                    include_curl=include_curl,
                )
                bin_dir = self.root / f"tools-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                    environment=environment,
                )
                self.assert_failed(result)
                self.assert_not_installed(bin_dir)

    def test_sha256_tool_fallbacks_and_absence(self) -> None:
        version = self.default_version
        self.make_release(version)
        available = tuple(
            tool for tool in ("sha256sum", "shasum", "openssl") if shutil.which(tool)
        )
        self.assertTrue(available)
        for index, tool in enumerate(available):
            with self.subTest(tool=tool):
                environment = self.restricted_environment(
                    f"digest-{index}",
                    (*BASE_TOOLS, tool),
                )
                bin_dir = self.root / f"digest-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--bin-dir",
                    str(bin_dir),
                    environment=environment,
                )
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertTrue(self.destination(bin_dir).exists())

        environment = self.restricted_environment("no-digest", BASE_TOOLS)
        result = self.run_install(
            "--version",
            version,
            environment=environment,
        )
        self.assert_failed(result, "no SHA-256 tool found")

    def test_strict_signature_requires_gpg_before_download(self) -> None:
        version = self.default_version
        self.make_release(version)
        digest_tool = next(
            tool
            for tool in ("sha256sum", "shasum", "openssl")
            if shutil.which(tool)
        )
        environment = self.restricted_environment(
            "no-gpg",
            (*BASE_TOOLS, digest_tool),
        )
        result = self.run_install(
            "--version",
            version,
            "--strict-signature",
            environment=environment,
        )
        self.assert_failed(result, "gpg is required")
        self.assert_no_curl()


class SignatureInstallTests(InstallerTestSupport):
    gpg_temporary: tempfile.TemporaryDirectory[str]
    gpg_home: Path
    first_key: TestKey
    second_key: TestKey
    primary_only_key: TestKey

    @classmethod
    def setUpClass(cls) -> None:
        require_real_gpg()
        cls.gpg_temporary = tempfile.TemporaryDirectory()
        cls.gpg_home = Path(cls.gpg_temporary.name) / "gnupg"
        cls.gpg_home.mkdir(mode=0o700)
        cls.first_key = generate_test_key(
            cls.gpg_home,
            "Valado Installer Test First <installer-first@test.invalid>",
            signing=True,
        )
        cls.second_key = generate_test_key(
            cls.gpg_home,
            "Valado Installer Test Second <installer-second@test.invalid>",
            signing=True,
        )
        cls.primary_only_key = generate_test_key(
            cls.gpg_home,
            "Valado Installer Test Primary <installer-primary@test.invalid>",
            signing=False,
        )

    @classmethod
    def tearDownClass(cls) -> None:
        gpgconf = shutil.which("gpgconf")
        if gpgconf is not None:
            subprocess.run(
                [gpgconf, "--homedir", str(cls.gpg_home), "--kill", "all"],
                check=False,
                capture_output=True,
            )
        cls.gpg_temporary.cleanup()

    def copy_installer(
        self,
        *,
        key: TestKey,
        subkey: str | None = None,
        digest: str | None = None,
    ) -> Path:
        content = INSTALL.read_text(encoding="utf-8")
        replacements = (
            ("EXPECTED_PRIMARY_FINGERPRINT", key.primary),
            ("EXPECTED_SIGNING_SUBKEY_FINGERPRINT", subkey or key.subkey),
            ("EXPECTED_PUBLIC_KEY_SHA256", digest or key.digest),
        )
        for name, value in replacements:
            pattern = re.compile(rf'^{name}="[^"]*"', re.MULTILINE)
            content, count = pattern.subn(f'{name}="{value}"', content)
            self.assertEqual(count, 1)
        script = self.root / "install-test.sh"
        self.write_executable(script, content)
        return script

    def write_certificate(self, key: TestKey) -> None:
        self.write_fixture("public.asc", key.certificate)

    def sign_manifest(self, key: TestKey, manifest: Path | None = None) -> None:
        selected_manifest = manifest or (self.fixtures / "SHA256SUMS")
        result = run_gpg(
            self.gpg_home,
            "--yes",
            "--local-user",
            f"{key.subkey}!",
            "--detach-sign",
            "--output",
            str(self.fixtures / "SHA256SUMS.sig"),
            str(selected_manifest),
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def prepare_signed_release(
        self,
        *,
        key: TestKey,
        script_key: TestKey | None = None,
        sign_key: TestKey | None = None,
        subkey: str | None = None,
        digest: str | None = None,
    ) -> Path:
        version = self.default_version
        self.make_release(version)
        self.write_certificate(key)
        self.sign_manifest(sign_key or key)
        return self.copy_installer(
            key=script_key or key,
            subkey=subkey,
            digest=digest,
        )

    def test_valid_strict_signature_with_disposable_anchor(self) -> None:
        script = self.prepare_signed_release(key=self.first_key)
        existing_gpg_homes = set(Path("/tmp").glob("valado-gpg.*"))
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(set(Path("/tmp").glob("valado-gpg.*")) - existing_gpg_homes, set())
        self.assertEqual(
            self.destination().read_bytes(),
            f"binary:{self.default_version}:darwin_arm64\n".encode(),
        )
        self.assertIn("OpenPGP signature verified", result.stdout)
        self.assertEqual(
            self.curl_lines(),
            [
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/SHA256SUMS",
                "https://raw.githubusercontent.com/soulcodex/valado/"
                f"{self.default_version}/release/public.asc",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/SHA256SUMS.sig",
                "https://github.com/soulcodex/valado/releases/download/"
                f"{self.default_version}/"
                f"{self.archive_name(self.default_version, 'darwin_arm64')}",
            ],
        )
        self.assertFalse((self.home / ".gnupg").exists())
        self.assert_clean()

    def test_invalid_signature_rejected_before_archive_download(self) -> None:
        script = self.prepare_signed_release(key=self.first_key)
        with (self.fixtures / "SHA256SUMS").open("a", encoding="utf-8") as manifest:
            manifest.write("tampered\n")
        existing_gpg_homes = set(Path("/tmp").glob("valado-gpg.*"))
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result, "GPG")
        self.assertEqual(set(Path("/tmp").glob("valado-gpg.*")) - existing_gpg_homes, set())
        self.assertNotIn(
            self.archive_name(self.default_version, "darwin_arm64"),
            "\n".join(self.curl_lines()),
        )
        self.assert_not_installed()

    def test_missing_signature_assets(self) -> None:
        for name in ("SHA256SUMS.sig", "public.asc"):
            with self.subTest(asset=name):
                script = self.prepare_signed_release(key=self.first_key)
                (self.fixtures / name).unlink()
                result = self.run_install(
                    "--version",
                    self.default_version,
                    "--strict-signature",
                    script=script,
                )
                self.assert_failed(result, "download failed")
                self.assert_not_installed()
                self.reset_curl_log()

    def test_wrong_public_key_digest(self) -> None:
        script = self.prepare_signed_release(
            key=self.second_key,
            script_key=self.first_key,
            sign_key=self.second_key,
        )
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result, "pinned digest")
        self.assert_not_installed()

    def test_signature_from_wrong_signing_key(self) -> None:
        script = self.prepare_signed_release(
            key=self.first_key,
            sign_key=self.second_key,
        )
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result, "GPG")
        self.assert_not_installed()

    def test_missing_signing_subkey_binding(self) -> None:
        script = self.prepare_signed_release(
            key=self.primary_only_key,
            script_key=self.primary_only_key,
            sign_key=self.second_key,
            subkey=self.second_key.subkey,
        )
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result, "bound signing subkey")
        self.assert_not_installed()

    def test_wrong_expected_primary_key(self) -> None:
        script = self.prepare_signed_release(
            key=self.second_key,
            script_key=self.first_key,
            sign_key=self.second_key,
            digest=self.second_key.digest,
        )
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            script=script,
        )
        self.assert_failed(result)
        self.assert_not_installed()

    def test_strict_failure_preserves_existing_binary(self) -> None:
        script = self.prepare_signed_release(key=self.first_key)
        bin_dir = self.root / "strict-preserve"
        bin_dir.mkdir()
        destination = self.destination(bin_dir)
        destination.write_text("old binary\n", encoding="utf-8")
        (self.fixtures / "SHA256SUMS.sig").write_bytes(b"invalid signature")
        result = self.run_install(
            "--version",
            self.default_version,
            "--strict-signature",
            "--bin-dir",
            str(bin_dir),
            "--force",
            script=script,
        )
        self.assert_failed(result, "GPG")
        self.assertEqual(destination.read_text(encoding="utf-8"), "old binary\n")
        self.assert_clean(bin_dir)

    def test_production_public_key_binding_is_real(self) -> None:
        version = self.default_version
        self.make_release(version)
        self.write_fixture("public.asc", PUBLIC_KEY.read_bytes())
        self.write_fixture("SHA256SUMS.sig", b"not a signature")
        result = self.run_install(
            "--version",
            version,
            "--strict-signature",
        )
        self.assert_failed(result, "GPG")
        self.assertNotIn("pinned digest", result.stderr)
        self.assertNotIn("bound signing subkey", result.stderr)
        self.assert_not_installed()

    def test_gpg_status_must_be_exact(self) -> None:
        require_real_gpg()
        version = self.default_version
        primary = install_constant("EXPECTED_PRIMARY_FINGERPRINT")
        subkey = install_constant("EXPECTED_SIGNING_SUBKEY_FINGERPRINT")
        self.make_release(version)
        self.write_fixture("public.asc", PUBLIC_KEY.read_bytes())
        self.write_fixture("SHA256SUMS.sig", b"stub signature")
        self.write_executable(self.fake_bin / "gpg", FAKE_GPG)
        status_file = self.root / "gpg-status.txt"
        cases = {
            "valid": (valid_status(subkey, primary), "0", True),
            "exit-failure": (valid_status(subkey, primary), "1", False),
            "duplicate-validsig": (valid_status(subkey, primary) * 2, "0", False),
            "wrong-primary": (valid_status(subkey, "0" * 40), "0", False),
            "forbidden-status": (
                "[GNUPG:] NO_PUBKEY 0CDE73F1F87D01DB\n"
                + valid_status(subkey, primary),
                "0",
                False,
            ),
            "no-validsig": ("[GNUPG:] NEWSIG\n", "0", False),
        }
        for index, (name, (status, exit_code, should_succeed)) in enumerate(
            cases.items()
        ):
            with self.subTest(case=name):
                self.reset_curl_log()
                status_file.write_text(status, encoding="utf-8")
                bin_dir = self.root / f"status-{index}"
                result = self.run_install(
                    "--version",
                    version,
                    "--strict-signature",
                    "--bin-dir",
                    str(bin_dir),
                    FAKE_GPG_STATUS=str(status_file),
                    FAKE_GPG_EXIT=exit_code,
                )
                if should_succeed:
                    self.assertEqual(result.returncode, 0, result.stderr)
                    self.assertTrue(self.destination(bin_dir).exists())
                else:
                    self.assert_failed(result)
                    self.assert_not_installed(bin_dir)


if __name__ == "__main__":
    unittest.main()

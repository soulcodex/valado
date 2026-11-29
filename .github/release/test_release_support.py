"""Shared fixtures for release verifier behavior tests."""

from __future__ import annotations

import hashlib
import io
import json
import os
import shutil
import subprocess
import sys
import tarfile
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

VERIFY = Path(__file__).with_name("verify.py")

PUBLIC_KEY = ROOT / "release/public.asc"

REAL_GPG = shutil.which("gpg")

GO_LICENSE = "third_party/licenses/go/LICENSE"
GO_PATENTS = "third_party/licenses/go/PATENTS"
GO_TEXT_PATHS = (GO_LICENSE, GO_PATENTS)

SHA = "a" * 40

OTHER_SHA = "b" * 40

REPO = "soulcodex/valado"

TAG = "v0.1.0"

RELEASE_ID = 123

TARGETS = ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64")

VALID_STATUS = (
    """\
[GNUPG:] NEWSIG
[GNUPG:] KEY_CONSIDERED 1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB 0
[GNUPG:] GOODSIG A23DAFF82D91392D Valado Release Signing <info@soulcodex.es>
[GNUPG:] VALIDSIG F9CD055DC254F2154F47AF4FA23DAFF82D91392D 2026-11-26 1795734000 0 4 0 22 8 00"""
    """ 1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB
[GNUPG:] TRUST_UNDEFINED 0 pgp
"""
)

GPG_KEY_LISTING = (
    """\
sec:-:255:22:0CDE73F1F87D01DB:1795613067:1858685067::-:::cSC:::::ed25519:::0:
fpr:::::::::1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB:
uid:-::::1795613067::8FA0C421E89C2BC126EA9472581746376D5277F9::"""
    """Valado Release Signing <info@soulcodex.es>::::::::::0:
ssb:-:255:22:A23DAFF82D91392D:1795613233:1858685233:::::s:::::ed25519::
fpr:::::::::F9CD055DC254F2154F47AF4FA23DAFF82D91392D:
"""
)

GPG_KEY_LISTING_WITHOUT_SUBKEY = """\
sec:-:255:22:0CDE73F1F87D01DB:1795613067:1858685067::-:::cSC:::::ed25519:::0:
fpr:::::::::1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB:
"""

FAKE_GPG = """\
#!/usr/bin/env python3
import os
import sys

args = sys.argv[1:]
if "--verify" in args:
    status = os.environ.get("FAKE_GPG_STATUS")
    if status is None:
        sys.exit(2)
    with open(status, encoding="utf-8") as fixture:
        sys.stdout.write(fixture.read())
    sys.exit(int(os.environ.get("FAKE_GPG_EXIT", "0")))
if "--list-secret-keys" in args and os.environ.get("FAKE_GPG_SECRET"):
    with open(os.environ["FAKE_GPG_SECRET"], encoding="utf-8") as fixture:
        sys.stdout.write(fixture.read())
    sys.exit(0)
real = os.environ["REAL_GPG"]
os.execv(real, [real, *args])
"""

FAKE_GH = """\
#!/usr/bin/env python3
import json
import os
import sys

args = sys.argv[1:]
if not args or args[0] != "api":
    sys.exit(2)
path = args[-1]
log = os.environ.get("FAKE_GH_LOG")
if log:
    with open(log, "a", encoding="utf-8") as output:
        output.write(" ".join(args) + "\\n")
with open(os.environ["FAKE_GH_RESPONSES"], encoding="utf-8") as source:
    responses = json.load(source)
if path not in responses:
    sys.exit(1)
print(json.dumps(responses[path]))
"""


def file_digest(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def load_go_texts() -> dict[str, bytes]:
    go = shutil.which("go")
    if go is None:
        raise unittest.SkipTest("go is required to build release archive fixtures")
    result = subprocess.run(  # noqa: S603 - local go toolchain; fixed module query
        [go, "list", "-m", "-f", "{{.Dir}}", "golang.org/x/mod"],
        cwd=ROOT,
        check=False,
        capture_output=True,
        text=True,
    )
    if result.returncode != 0:
        raise unittest.SkipTest(
            "golang.org/x/mod module cache is required for release archive fixtures"
        )
    directory = Path(result.stdout.strip())
    return {name: (directory / Path(name).name).read_bytes() for name in GO_TEXT_PATHS}


def make_tar_gz(entries: list[tuple[str, bytes]]) -> bytes:
    buffer = io.BytesIO()
    with tarfile.open(fileobj=buffer, mode="w:gz") as archive:
        for name, content in entries:
            info = tarfile.TarInfo(name)
            info.size = len(content)
            archive.addfile(info, io.BytesIO(content))
    return buffer.getvalue()


def write_executable(path: Path, content: str) -> None:
    path.write_text(content, encoding="utf-8")
    path.chmod(0o755)


def release(release_id: int, tag: str, draft: bool, sha: str) -> dict[str, object]:
    return {"id": release_id, "tag_name": tag, "draft": draft, "target_commitish": sha}


def asset(
    name: str, digest: str, *, state: str = "uploaded", digest_value: str | None = None
) -> dict[str, object]:
    return {
        "name": name,
        "state": state,
        "digest": f"sha256:{digest}" if digest_value is None else digest_value,
    }


class ReleaseVerificationTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        if not REAL_GPG:
            raise unittest.SkipTest("gpg is required for release verification tests")

    def setUp(self) -> None:
        self.temporary = tempfile.TemporaryDirectory()
        self.root = Path(self.temporary.name)
        self.bin_dir = self.root / "bin"
        self.bin_dir.mkdir()
        write_executable(self.bin_dir / "gpg", FAKE_GPG)
        write_executable(self.bin_dir / "gh", FAKE_GH)
        self.status = self.root / "status.txt"
        self.status.write_text(VALID_STATUS, encoding="utf-8")
        self.secret = self.root / "secret.txt"
        self.secret.write_text(GPG_KEY_LISTING, encoding="utf-8")
        self.gh_log = self.root / "gh.log"
        self.responses = self.root / "responses.json"
        self.responses.write_text("{}", encoding="utf-8")
        self.gnupg_home = self.root / "gnupg"
        self.gnupg_home.mkdir(mode=0o700)
        self._go_texts: dict[str, bytes] | None = None

    def tearDown(self) -> None:
        self.temporary.cleanup()

    def environment(self, **overrides: str) -> dict[str, str]:
        environment = dict(os.environ)
        environment["PATH"] = f"{self.bin_dir}{os.pathsep}{environment['PATH']}"
        environment["REAL_GPG"] = REAL_GPG or ""
        environment["FAKE_GPG_STATUS"] = str(self.status)
        environment["FAKE_GPG_SECRET"] = str(self.secret)
        environment["FAKE_GH_RESPONSES"] = str(self.responses)
        environment["FAKE_GH_LOG"] = str(self.gh_log)
        environment["GITHUB_REPOSITORY"] = REPO
        environment["GNUPGHOME"] = str(self.gnupg_home)
        environment.update(overrides)
        return environment

    def run_verify(self, *arguments: str, **overrides: str) -> subprocess.CompletedProcess[str]:
        return subprocess.run(  # noqa: S603 - current interpreter runs repo verifier
            [sys.executable, str(VERIFY), *arguments],
            cwd=ROOT,
            env=self.environment(**overrides),
            check=False,
            capture_output=True,
            text=True,
        )

    def set_responses(self, responses: dict[str, object]) -> None:
        self.responses.write_text(json.dumps(responses), encoding="utf-8")

    def make_bundle(self, *, version: str = "0.1.0") -> Path:
        bundle = self.root / "bundle"
        bundle.mkdir()
        names = [f"valado_{version}_{target}.tar.gz" for target in TARGETS]
        texts = self.go_texts()
        for name in names:
            entries = [("valado", f"binary:{name}".encode()), *texts.items()]
            (bundle / name).write_bytes(make_tar_gz(entries))
        lines = [f"{file_digest(bundle / name)}  {name}" for name in names]
        (bundle / "SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="utf-8")
        (bundle / "SHA256SUMS.sig").write_bytes(b"public-fixture-placeholder")
        return bundle

    def go_texts(self) -> dict[str, bytes]:
        if self._go_texts is None:
            self._go_texts = load_go_texts()
        return self._go_texts

    def archive_entries(self, *, omit: str | None = None) -> list[tuple[str, bytes]]:
        return [
            ("valado", b"binary"),
            *((name, content) for name, content in self.go_texts().items() if name != omit),
        ]

    def set_archive(self, bundle: Path, name: str, entries: list[tuple[str, bytes]]) -> None:
        archive = bundle / name
        archive.write_bytes(make_tar_gz(entries))
        manifest = bundle / "SHA256SUMS"
        lines = manifest.read_text(encoding="utf-8").splitlines()
        manifest.write_text(
            "\n".join(
                f"{file_digest(archive)}  {name}" if line.endswith(f"  {name}") else line
                for line in lines
            )
            + "\n",
            encoding="utf-8",
        )

    def bundle_digests(self, bundle: Path) -> dict[str, str]:
        return {path.name: file_digest(path) for path in sorted(bundle.iterdir()) if path.is_file()}

    def standard_responses(self, bundle: Path, **changes: object) -> dict[str, object]:
        digests = self.bundle_digests(bundle)
        names = sorted(digests)
        assets = [asset(name, digests[name]) for name in names]
        responses: dict[str, object] = {
            f"repos/{REPO}/releases?per_page=100": [[release(RELEASE_ID, TAG, True, SHA)]],
            f"repos/{REPO}/releases/{RELEASE_ID}": release(RELEASE_ID, TAG, True, SHA),
            f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [assets],
            f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
        }
        responses.update(changes)
        return responses

    def assert_no_write_calls(self) -> None:
        if not self.gh_log.exists():
            return
        for line in self.gh_log.read_text(encoding="utf-8").splitlines():
            for marker in ("--method", " -X ", "POST", "PATCH", "DELETE"):
                self.assertNotIn(marker, line)

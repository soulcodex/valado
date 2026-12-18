"""Shared harness for release verifier behavior tests."""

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
from typing import ClassVar

from test_release_fixtures import (
    GO_TEXT_PATHS,
    GPG_KEY_LISTING,
    PUBLIC_KEY_CHECK,
    RELEASE_ID,
    REPO,
    ROOT,
    SHA,
    TAG,
    TARGETS,
    VALID_STATUS,
    VERIFY,
)


def temporary_root(test: unittest.TestCase) -> Path:
    root = Path(tempfile.mkdtemp())
    test.addCleanup(shutil.rmtree, root, ignore_errors=True)
    return root


def cast_object(value: object) -> dict[object, object]:
    if not isinstance(value, dict):
        raise AssertionError("expected a JSON object")
    return value


def file_digest(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def load_go_texts() -> dict[str, bytes]:
    go = shutil.which("go")
    if go is None:
        raise unittest.SkipTest("go is required to build release archive fixtures")
    result = subprocess.run(  # noqa: S603 - local go toolchain, fixed module query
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


def make_tar_gz(entries: list[tuple[str, bytes]], *, directories: tuple[str, ...] = ()) -> bytes:
    buffer = io.BytesIO()
    with tarfile.open(fileobj=buffer, mode="w:gz") as archive:
        for name in directories:
            info = tarfile.TarInfo(name)
            info.type = tarfile.DIRTYPE
            info.mode = 0o755
            archive.addfile(info)
        for name, content in entries:
            info = tarfile.TarInfo(name)
            info.size = len(content)
            archive.addfile(info, io.BytesIO(content))
    return buffer.getvalue()


def write_executable(path: Path, content: str) -> None:
    path.write_text(content, encoding="utf-8")
    path.chmod(0o755)


def release(
    release_id: int, tag: str, draft: bool, sha: str, *, immutable: bool = False
) -> dict[str, object]:
    return {
        "id": release_id,
        "tag_name": tag,
        "draft": draft,
        "target_commitish": sha,
        "immutable": immutable,
    }


def asset(
    name: str, digest: str, *, state: str = "uploaded", digest_value: str | None = None
) -> dict[str, object]:
    return {
        "name": name,
        "state": state,
        "digest": f"sha256:{digest}" if digest_value is None else digest_value,
    }


class ReleaseVerificationTest(unittest.TestCase):
    public_key_check: ClassVar[str] = PUBLIC_KEY_CHECK

    def setUp(self) -> None:
        self.root = temporary_root(self)
        self.status = self.root / "status.txt"
        self.status.write_text(VALID_STATUS, encoding="utf-8")
        self.secret = self.root / "secret.txt"
        self.secret.write_text(GPG_KEY_LISTING, encoding="utf-8")
        self.captures = self.root / "captures"
        self.captures.mkdir()
        self.gpg_captures = self.root / "gpg-captures"
        self.gpg_captures.mkdir()
        self.responses_data: dict[str, object] = {}
        self.tag_refs_override: str | None = None
        self.commit_override: dict[str, object] | None = None
        self.gnupg_home = self.root / "gnupg"
        self.gnupg_home.mkdir(mode=0o700)
        self._go_texts: dict[str, bytes] | None = None

    def environment(self, **overrides: str) -> dict[str, str]:
        environment = dict(os.environ)
        environment["GNUPGHOME"] = str(self.gnupg_home)
        environment.update(overrides)
        return environment

    def run_verify(self, *arguments: str, **overrides: str) -> subprocess.CompletedProcess[str]:
        status_code = int(overrides.pop("FAKE_GPG_EXIT", "0"))
        self.materialize_captures(status_code)
        command = [sys.executable, str(VERIFY), *arguments]
        if arguments and arguments[0] in {"draft", "uploaded", "published"}:
            command.extend(("--captures", str(self.captures)))
        if arguments and arguments[0] in {
            "uploaded",
            "published",
            "bundle",
            "typescript-bundle",
        }:
            command.extend(("--gpg-captures", str(self.gpg_captures)))
        if arguments and arguments[0] == "signing-key":
            command.extend(("--captures", str(self.gpg_captures)))
        return subprocess.run(  # noqa: S603 - current interpreter runs repo verifier
            command,
            cwd=ROOT,
            env=self.environment(**overrides),
            check=False,
            capture_output=True,
            text=True,
        )

    def set_responses(self, responses: dict[str, object]) -> None:
        self.responses_data = responses

    def materialize_captures(self, status_code: int) -> None:
        release_key = f"repos/{REPO}/releases/{RELEASE_ID}"
        assets_key = f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100"
        tag_key = f"repos/{REPO}/git/ref/tags/{TAG}"
        releases = self.responses_data.get(f"repos/{REPO}/releases?per_page=100", [[]])
        release_value = self.responses_data.get(release_key, release(RELEASE_ID, TAG, True, SHA))
        assets = self.responses_data.get(assets_key, [[]])
        (self.captures / "releases.json").write_text(json.dumps(releases), encoding="utf-8")
        (self.captures / "release.json").write_text(json.dumps(release_value), encoding="utf-8")
        (self.captures / "assets.json").write_text(json.dumps(assets), encoding="utf-8")
        tag_value = self.responses_data.get(tag_key, {"object": {"type": "commit", "sha": SHA}})
        target = cast_object(tag_value).get("object")
        target = cast_object(target)
        object_type = target.get("type")
        object_sha = target.get("sha")
        if not isinstance(object_sha, str):
            object_sha = SHA
        if object_type == "tag":
            nested = self.responses_data.get(f"repos/{REPO}/git/tags/{object_sha}", {})
            nested_target = cast_object(cast_object(nested).get("object"))
            peeled = nested_target.get("sha")
            if not isinstance(peeled, str):
                peeled = SHA
            lines = [f"{object_sha}\trefs/tags/{TAG}", f"{peeled}\trefs/tags/{TAG}^{{}}"]
        else:
            lines = [f"{object_sha}\trefs/tags/{TAG}"]
        tag_refs = self.tag_refs_override
        if tag_refs is None:
            tag_refs = "\n".join(lines) + "\n"
        (self.captures / "tag-refs.txt").write_text(tag_refs, encoding="utf-8")
        commit = self.commit_override or {"sha": SHA, "commit": {}}
        (self.captures / "commit.json").write_text(json.dumps(commit), encoding="utf-8")
        (self.gpg_captures / "public-key-check-sigs.txt").write_text(
            self.public_key_check, encoding="utf-8"
        )
        (self.gpg_captures / "secret-key-list.txt").write_text(
            self.secret.read_text(encoding="utf-8"), encoding="utf-8"
        )
        for name in ("SHA256SUMS", "TYPESCRIPT_SHA256SUMS"):
            (self.gpg_captures / f"{name}.status.txt").write_text(
                self.status.read_text(encoding="utf-8"), encoding="utf-8"
            )
            (self.gpg_captures / f"{name}.returncode.txt").write_text(
                f"{status_code}\n", encoding="utf-8"
            )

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

    def set_archive(
        self,
        bundle: Path,
        name: str,
        entries: list[tuple[str, bytes]],
        *,
        directories: tuple[str, ...] = (),
    ) -> None:
        archive = bundle / name
        archive.write_bytes(make_tar_gz(entries, directories=directories))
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
        return

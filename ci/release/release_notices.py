"""Verify the shared Go license and patent texts inside release archives."""

from __future__ import annotations

import hashlib
import tarfile
from pathlib import Path
from typing import IO

from verification_support import fail

GO_LICENSE_DIGEST = "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"
GO_PATENTS_DIGEST = "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc"
GO_TEXT_DIGESTS = {
    "third_party/licenses/go/LICENSE": GO_LICENSE_DIGEST,
    "third_party/licenses/go/PATENTS": GO_PATENTS_DIGEST,
}


def hash_stream(source: IO[bytes]) -> str:
    digest = hashlib.sha256()
    for chunk in iter(lambda: source.read(1024 * 1024), b""):
        digest.update(chunk)
    return digest.hexdigest()


def require_regular_file(path: Path, label: str) -> None:
    if path.is_symlink() or not path.is_file():
        fail(f"{label} is missing, not a regular file, or a symlink: {path}")


def verify_archive_go_texts(archive: Path) -> None:
    try:
        with tarfile.open(archive, mode="r:gz") as source:
            members: dict[str, tarfile.TarInfo] = {}
            for member in source.getmembers():
                if member.name not in GO_TEXT_DIGESTS:
                    continue
                if member.name in members:
                    fail(f"archive contains a duplicate Go text: {archive.name}: {member.name}")
                members[member.name] = member
            for name, expected_digest in GO_TEXT_DIGESTS.items():
                member = members.get(name)
                if member is None:
                    fail(f"archive is missing a Go text: {archive.name}: {name}")
                if not member.isfile():
                    fail(f"archive Go text is not a regular file: {archive.name}: {name}")
                extracted = source.extractfile(member)
                if extracted is None:
                    fail(f"archive Go text cannot be read: {archive.name}: {name}")
                with extracted:
                    actual_digest = hash_stream(extracted)
                if actual_digest != expected_digest:
                    fail(f"archive Go text digest does not match: {archive.name}: {name}")
    except (EOFError, OSError, tarfile.TarError) as error:
        fail(f"archive cannot be read as tar.gz: {archive.name}: {error}")

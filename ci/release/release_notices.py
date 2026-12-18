"""Verify the shared Go license and patent texts inside release archives."""

from __future__ import annotations

import tarfile
from pathlib import Path

from verification_support import fail

GO_TEXT_NAMES = ("LICENSE", "PATENTS")
GO_TEXT_PATHS = tuple(f"third_party/licenses/go/{name}" for name in GO_TEXT_NAMES)


def require_regular_file(path: Path, label: str) -> None:
    if path.is_symlink() or not path.is_file():
        fail(f"{label} is missing, not a regular file, or a symlink: {path}")


def verify_archive_go_texts(archive: Path) -> None:
    try:
        with tarfile.open(archive, mode="r:gz") as source:
            members: dict[str, tarfile.TarInfo] = {}
            for member in source.getmembers():
                if member.name not in GO_TEXT_PATHS:
                    continue
                if member.name in members:
                    fail(f"archive contains a duplicate Go text: {archive.name}: {member.name}")
                members[member.name] = member
            for name in GO_TEXT_PATHS:
                member = members.get(name)
                if member is None:
                    fail(f"archive is missing a Go text: {archive.name}: {name}")
                if not member.isfile():
                    fail(f"archive Go text is not a regular file: {archive.name}: {name}")
                extracted = source.extractfile(member)
                if extracted is None:
                    fail(f"archive Go text cannot be read: {archive.name}: {name}")
                with extracted:
                    if not extracted.read(1):
                        fail(f"archive Go text is empty: {archive.name}: {name}")
    except (EOFError, OSError, tarfile.TarError) as error:
        fail(f"archive cannot be read as tar.gz: {archive.name}: {error}")

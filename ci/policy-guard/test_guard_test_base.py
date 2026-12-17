"""Shared test-case setup and repository observation for guard Action tests."""

from __future__ import annotations

import hashlib
import shutil
import tempfile
import unittest
from pathlib import Path
from typing import ClassVar

from test_guard_fixtures import (
    DriverSelection,
    Native,
    RepositoryFixture,
    create_repository,
    finish_feature,
    native_context,
    start_feature,
)


def repository_manifest(root: Path) -> dict[str, tuple[str, int]]:
    manifest: dict[str, tuple[str, int]] = {}
    for path in sorted(root.rglob("*")):
        if not path.is_file():
            continue
        relative = path.relative_to(root).as_posix()
        manifest[relative] = (
            hashlib.sha256(path.read_bytes()).hexdigest(),
            path.stat().st_mode & 0o777,
        )
    return manifest


class GuardDriverTestBase(unittest.TestCase):
    native: ClassVar[Native]

    @classmethod
    def setUpClass(cls) -> None:
        cls.native = native_context()

    def temp_dir(self) -> Path:
        root = Path(tempfile.mkdtemp(prefix="valado-guard-"))
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        return root

    def boundary_selection(self, base: Path) -> tuple[RepositoryFixture, DriverSelection]:
        repository = create_repository(base)
        base_oid = start_feature(repository)
        repository.write("README.md", "candidate\n")
        repository.commit("candidate")
        head_oid, candidate = finish_feature(repository)
        return repository, DriverSelection(base_oid, head_oid, candidate, self.native)

    def type_script_selection(self, base: Path) -> tuple[RepositoryFixture, DriverSelection]:
        repository, selection = self.boundary_selection(base)
        return repository, DriverSelection(
            selection.base,
            selection.head,
            selection.candidate,
            self.native,
            adapter="typescript",
            projects=("packages/a/tsconfig.json", "tsconfig.json"),
        )

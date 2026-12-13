"""Real-CLI comparison tests for the Valado policy guard Action driver."""

from __future__ import annotations

import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path
from typing import Callable, ClassVar

from test_guard_fixture_data import GO_MOD, MANIFEST, UPDATED_ALLOWED_A
from test_guard_fixtures import (
    DriverSelection,
    Native,
    RepositoryFixture,
    build_cli,
    create_repository,
    finish_feature,
    native_context,
    start_feature,
)
from test_guard_runner import LiveRun, run_live_driver
from test_guard_support import LiveCliCase, guard_document, run_direct_guard
from test_guard_test_base import repository_manifest


class GuardDriverLiveTests(unittest.TestCase):
    native: ClassVar[Native]
    binary: ClassVar[Path]
    build: ClassVar[Path]

    @classmethod
    def setUpClass(cls) -> None:
        cls.native = native_context()
        cls.build = Path(tempfile.mkdtemp(prefix="valado-action-cli-"))
        cls.addClassCleanup(shutil.rmtree, cls.build, ignore_errors=True)
        cls.binary = build_cli(cls.build / "valado")

    def temp_dir(self) -> Path:
        root = Path(tempfile.mkdtemp(prefix="valado-live-"))
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        return root

    def build_case(
        self, mutate: Callable[[RepositoryFixture], None]
    ) -> tuple[RepositoryFixture, DriverSelection]:
        base = self.temp_dir()
        repository = create_repository(base)
        base_oid = start_feature(repository)
        mutate(repository)
        head_oid, candidate = finish_feature(repository)
        return repository, DriverSelection(base_oid, head_oid, candidate, self.native)

    def run_live(
        self, repository: RepositoryFixture, selection: DriverSelection, case: LiveCliCase
    ) -> LiveRun:
        return run_live_driver(self.binary, self.temp_dir(), repository, selection, case)

    def assert_result_matches(
        self, run: LiveRun, direct: subprocess.CompletedProcess[bytes]
    ) -> None:
        self.assertEqual(direct.returncode, run.completed.returncode)
        self.assertFalse(direct.stderr, direct.stderr)
        self.assertIsNotNone(run.result)
        if run.result is None:
            self.fail("expected a retained raw guard result")
        self.assertEqual(direct.stdout, run.result)

    def test_ready_implementation_matches_direct_cli(self) -> None:
        def mutate(repository: RepositoryFixture) -> None:
            marker = repository.root.parent / "candidate-installer-ran.txt"
            repository.write("internal/a/a.go", UPDATED_ALLOWED_A)
            repository.write("install.sh", f"#!/bin/sh\ntouch '{marker}'\n")
            repository.commit("ready implementation")

        repository, selection = self.build_case(mutate)
        before = repository_manifest(repository.root)
        direct = run_direct_guard(self.binary, repository, selection)
        run = self.run_live(repository, selection, LiveCliCase())
        self.assertEqual(0, direct.returncode, direct.stderr)
        self.assertEqual(0, run.completed.returncode, run.completed.stderr)
        self.assert_result_matches(run, direct)
        self.assertEqual(before, repository_manifest(repository.root))
        document = guard_document(direct)
        self.assertEqual("implementation", document.get("classification"))
        self.assertIs(True, document.get("technicalReady"))
        if run.evidence is None:
            self.fail("expected a retained evidence directory")
        self.assertEqual(
            {
                "classification": "implementation",
                "technical-ready": "true",
                "proposal-reviewable": "false",
                "review-required": "false",
                "result-path": str(run.evidence / "guard-result.json"),
            },
            run.outputs,
        )
        self.assertTrue(run.fixture.installer_marker.exists())
        self.assertFalse((repository.root.parent / "candidate-installer-ran.txt").exists())

    def test_policy_only_ready_matches_direct_cli(self) -> None:
        def mutate(repository: RepositoryFixture) -> None:
            policy = MANIFEST.replace("max_findings: 10", "max_findings: 12", 1)
            repository.write("valado.yaml", policy)
            repository.commit("policy only")

        repository, selection = self.build_case(mutate)
        direct = run_direct_guard(self.binary, repository, selection)
        run = self.run_live(repository, selection, LiveCliCase())
        self.assertEqual(0, direct.returncode, direct.stderr)
        self.assertEqual(0, run.completed.returncode, run.completed.stderr)
        self.assert_result_matches(run, direct)
        document = guard_document(direct)
        self.assertEqual("policy-proposal", document.get("classification"))
        self.assertIs(True, document.get("technicalReady"))
        self.assertIs(True, document.get("proposalReviewable"))
        self.assertIs(True, document.get("reviewRequired"))
        self.assertEqual("policy-proposal", run.outputs.get("classification"))
        self.assertEqual("true", run.outputs.get("technical-ready"))
        self.assertEqual("true", run.outputs.get("proposal-reviewable"))
        self.assertEqual("true", run.outputs.get("review-required"))

    def test_control_only_matches_direct_cli(self) -> None:
        def mutate(repository: RepositoryFixture) -> None:
            repository.write("go.mod", GO_MOD + "// resolution comment\n")
            repository.commit("control only")

        repository, selection = self.build_case(mutate)
        direct = run_direct_guard(self.binary, repository, selection)
        run = self.run_live(repository, selection, LiveCliCase())
        self.assertEqual(0, direct.returncode, direct.stderr)
        self.assertEqual(0, run.completed.returncode, run.completed.stderr)
        self.assert_result_matches(run, direct)
        document = guard_document(direct)
        self.assertEqual("control-change", document.get("classification"))
        self.assertIs(True, document.get("technicalReady"))
        self.assertIs(False, document.get("proposalReviewable"))
        self.assertIs(True, document.get("reviewRequired"))
        self.assertEqual("control-change", run.outputs.get("classification"))
        self.assertEqual("true", run.outputs.get("technical-ready"))
        self.assertEqual("false", run.outputs.get("proposal-reviewable"))
        self.assertEqual("true", run.outputs.get("review-required"))

    def test_split_commit_mixed_matches_direct_cli(self) -> None:
        def mutate(repository: RepositoryFixture) -> None:
            repository.write("internal/a/a.go", UPDATED_ALLOWED_A)
            repository.commit("code first")
            policy = MANIFEST.replace("max_findings: 10", "max_findings: 12", 1)
            repository.write("valado.yaml", policy)
            repository.commit("policy second")

        repository, selection = self.build_case(mutate)
        direct = run_direct_guard(self.binary, repository, selection)
        run = self.run_live(repository, selection, LiveCliCase())
        self.assertEqual(1, direct.returncode, direct.stderr)
        self.assertEqual(1, run.completed.returncode)
        self.assert_result_matches(run, direct)
        document = guard_document(direct)
        self.assertEqual("mixed-change", document.get("classification"))
        self.assertIs(False, document.get("technicalReady"))
        self.assertIs(False, document.get("proposalReviewable"))
        self.assertIs(False, document.get("reviewRequired"))
        self.assertEqual({}, run.outputs)
        self.assertIn(b"guard exited 1", run.completed.stderr)

    def test_non_ready_policy_proposal_matches_direct_cli(self) -> None:
        def mutate(repository: RepositoryFixture) -> None:
            policy = MANIFEST.replace(
                "allow: { components: [b], kinds: [project] }",
                "allow: { kinds: [standard-library] }",
                1,
            )
            repository.write("valado.yaml", policy)
            repository.commit("future policy")

        repository, selection = self.build_case(mutate)
        direct = run_direct_guard(self.binary, repository, selection)
        run = self.run_live(repository, selection, LiveCliCase())
        self.assertEqual(1, direct.returncode, direct.stderr)
        self.assertEqual(1, run.completed.returncode)
        self.assert_result_matches(run, direct)
        document = guard_document(direct)
        self.assertEqual("policy-proposal", document.get("classification"))
        self.assertIs(False, document.get("technicalReady"))
        self.assertIs(True, document.get("proposalReviewable"))
        self.assertIs(True, document.get("reviewRequired"))
        self.assertEqual({}, run.outputs)
        self.assertIn(b"guard exited 1", run.completed.stderr)

    def test_missing_control_evidence_matches_direct_cli(self) -> None:
        def mutate(repository: RepositoryFixture) -> None:
            repository.write("internal/a/a.go", UPDATED_ALLOWED_A)
            repository.commit("ready implementation")

        repository, selection = self.build_case(mutate)
        direct = run_direct_guard(self.binary, repository, selection, ("controls/missing.txt",))
        run = self.run_live(repository, selection, LiveCliCase(controls="controls/missing.txt\n"))
        self.assertEqual(1, direct.returncode, direct.stderr)
        self.assertEqual(1, run.completed.returncode)
        self.assert_result_matches(run, direct)
        document = guard_document(direct)
        self.assertEqual("incomplete", document.get("result"))
        self.assertIs(False, document.get("technicalReady"))
        self.assertEqual({}, run.outputs)
        self.assertIn(b"guard exited 1", run.completed.stderr)


if __name__ == "__main__":
    unittest.main()

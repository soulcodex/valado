"""Executable boundary tests for the Valado policy guard Action driver."""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path
from typing import Mapping, cast

from test_guard_support import (
    EMPTY_INSTALLER,
    FAILING_INSTALLER,
    DriverSelection,
    FakeCliCase,
    Native,
    RepositoryFixture,
    copy_action_modules,
    create_repository,
    encode_json,
    evidence_directory,
    finish_feature,
    native_context,
    read_outputs,
    run_fake_driver,
    start_feature,
    valid_envelope,
)


def contradiction_payloads(selection: DriverSelection) -> list[tuple[str, bytes]]:
    cases: list[tuple[str, bytes]] = []
    envelope = valid_envelope(selection)
    envelope["result"] = "violation"
    cases.append(("result not pass", encode_json(envelope)))
    envelope = valid_envelope(selection)
    envelope["result"] = []
    cases.append(("result wrong type", encode_json(envelope)))
    envelope = valid_envelope(selection)
    envelope["technicalReady"] = False
    cases.append(("technical not ready", encode_json(envelope)))
    envelope = valid_envelope(selection)
    envelope["technicalReady"] = "true"
    cases.append(("technical wrong type", encode_json(envelope)))
    envelope = valid_envelope(selection)
    context = cast(dict[str, object], envelope["context"])
    context["verified"] = False
    cases.append(("context unverified", encode_json(envelope)))
    envelope = valid_envelope(selection)
    envelope["base"] = {"kind": "commit", "oid": "0" * 40}
    cases.append(("base mismatch", encode_json(envelope)))
    envelope = valid_envelope(selection)
    envelope["candidate"] = {"kind": "commit", "oid": "0" * 40}
    cases.append(("candidate mismatch", encode_json(envelope)))
    envelope = valid_envelope(selection)
    envelope["classification"] = "bogus"
    cases.append(("classification", encode_json(envelope)))
    envelope = valid_envelope(selection)
    context = cast(dict[str, object], envelope["context"])
    expected = cast(dict[str, object], context["expected"])
    expected["goos"] = "plan9"
    cases.append(("expected context", encode_json(envelope)))
    envelope = valid_envelope(selection)
    context = cast(dict[str, object], envelope["context"])
    observed = cast(dict[str, object], context["observed"])
    observed["cgo"] = selection.native.cgo != "1"
    cases.append(("observed context", encode_json(envelope)))
    return cases


class GuardDriverBoundaryTests(unittest.TestCase):
    native: Native

    @classmethod
    def setUpClass(cls) -> None:
        cls.native = native_context()

    def temp_dir(self) -> Path:
        return Path(self.enterContext(tempfile.TemporaryDirectory(prefix="valado-guard-")))

    def boundary_selection(self, base: Path) -> tuple[RepositoryFixture, DriverSelection]:
        repository = create_repository(base)
        base_oid = start_feature(repository)
        repository.write("README.md", "candidate\n")
        repository.commit("candidate")
        head_oid, candidate = finish_feature(repository)
        return repository, DriverSelection(base_oid, head_oid, candidate, self.native)

    def test_success_publishes_typed_outputs_and_raw_result(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        run = run_fake_driver(
            base, repository, selection, FakeCliCase(result=encode_json(valid_envelope(selection)))
        )
        self.assertEqual(0, run.completed.returncode, run.completed.stderr)
        self.assertTrue(run.fixture.installer_marker.exists())
        self.assertEqual(1, len(run.guard_marker.read_text(encoding="utf-8").splitlines()))
        self.assertNotIn("--control", run.argv_path.read_text(encoding="utf-8").splitlines())
        evidence = evidence_directory(run.fixture)
        if evidence is None:
            self.fail("expected a retained evidence directory")
        self.assertEqual(
            {
                "classification": "implementation",
                "technical-ready": "true",
                "proposal-reviewable": "false",
                "review-required": "false",
                "result-path": str(evidence / "guard-result.json"),
            },
            read_outputs(run.fixture),
        )
        self.assertEqual(5, len(run.fixture.output_path.read_text(encoding="utf-8").splitlines()))
        self.assertEqual(
            run.result_path.read_bytes(), (evidence / "guard-result.json").read_bytes()
        )

    def test_guard_nonzero_exit_is_propagated_without_outputs(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        payload = encode_json(valid_envelope(selection))
        for code in (1, 2):
            with self.subTest(code=code):
                run = run_fake_driver(
                    self.temp_dir(),
                    repository,
                    selection,
                    FakeCliCase(result=payload, exit_code=code),
                )
                self.assertEqual(code, run.completed.returncode)
                self.assertFalse(run.fixture.output_path.exists())
                self.assertIn(f"guard exited {code}".encode(), run.completed.stderr)
                evidence = evidence_directory(run.fixture)
                if evidence is None:
                    self.fail("expected a retained evidence directory")
                self.assertEqual(payload, (evidence / "guard-result.json").read_bytes())

    def test_signal_termination_is_a_harness_failure_without_outputs(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        run = run_fake_driver(base, repository, selection, FakeCliCase(signal=True))
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.output_path.exists())
        self.assertIn(b"guard exited", run.completed.stderr)

    def test_acquisition_failure_has_no_outputs(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        run = run_fake_driver(base, repository, selection, FakeCliCase(installer=FAILING_INSTALLER))
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.output_path.exists())
        self.assertTrue(run.fixture.installer_marker.exists())
        self.assertFalse(run.guard_marker.exists())
        self.assertIn(b"trusted CLI acquisition failed", run.completed.stderr)

    def test_missing_trusted_installer_has_no_outputs(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        run = run_fake_driver(base, repository, selection, FakeCliCase(install=False))
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.output_path.exists())
        self.assertFalse(run.fixture.installer_marker.exists())
        self.assertFalse(run.guard_marker.exists())
        self.assertIn(b"trusted installer is unavailable", run.completed.stderr)

    def test_version_mismatch_has_no_outputs(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        run = run_fake_driver(base, repository, selection, FakeCliCase(reported_version="v9.9.9"))
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.output_path.exists())
        self.assertFalse(run.guard_marker.exists())
        self.assertIn(b"acquired CLI does not match the selected release", run.completed.stderr)

    def test_missing_acquired_executable_has_no_outputs(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        run = run_fake_driver(base, repository, selection, FakeCliCase(installer=EMPTY_INSTALLER))
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.output_path.exists())
        self.assertFalse(run.guard_marker.exists())
        self.assertIn(b"trusted CLI acquisition produced no executable", run.completed.stderr)

    def test_malformed_or_missing_success_result_is_rejected(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        payloads = {
            "empty": b"",
            "invalid": b"not json",
            "array": b"[]",
            "missing header": b'{"apiVersion":"valado.soulcodex.link/v1alpha1"}',
        }
        for name, payload in payloads.items():
            with self.subTest(name=name):
                run = run_fake_driver(
                    self.temp_dir(), repository, selection, FakeCliCase(result=payload)
                )
                self.assertEqual(2, run.completed.returncode)
                self.assertFalse(run.fixture.output_path.exists())
                self.assertIn(b"guard result", run.completed.stderr)

    def test_contradictory_success_result_is_rejected(self) -> None:
        repository, selection = self.boundary_selection(self.temp_dir())
        for name, payload in contradiction_payloads(selection):
            with self.subTest(name=name):
                run = run_fake_driver(
                    self.temp_dir(), repository, selection, FakeCliCase(result=payload)
                )
                self.assertEqual(2, run.completed.returncode)
                self.assertFalse(run.fixture.output_path.exists())
                self.assertFalse(run.completed.stdout)
                self.assertIn(b"policy-guard:", run.completed.stderr)

    def test_event_binding_mismatch_fails_before_acquisition(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        overrides: list[tuple[str, Mapping[str, str]]] = [
            ("event", {"GITHUB_EVENT_NAME": "push"}),
            ("ref", {"GITHUB_REF": "refs/heads/main"}),
            ("base", {"VALADO_BASE": "0" * 40}),
            ("head", {"VALADO_HEAD": "0" * 40}),
            ("sha", {"GITHUB_SHA": "0" * 40}),
        ]
        for name, values in overrides:
            with self.subTest(name=name):
                run = run_fake_driver(
                    self.temp_dir(), repository, selection, FakeCliCase(overrides=values)
                )
                self.assertEqual(2, run.completed.returncode)
                self.assertFalse(run.fixture.installer_marker.exists())
                self.assertFalse(run.guard_marker.exists())
                self.assertFalse(run.fixture.output_path.exists())
        events: list[tuple[str, object]] = [
            ("missing", {}),
            ("wrong type", {"pull_request": []}),
        ]
        for name, event in events:
            with self.subTest(name=name):
                run = run_fake_driver(
                    self.temp_dir(), repository, selection, FakeCliCase(event=event)
                )
                self.assertEqual(2, run.completed.returncode)
                self.assertFalse(run.fixture.installer_marker.exists())
                self.assertFalse(run.fixture.output_path.exists())

    def test_action_path_inside_workspace_fails_before_acquisition(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        workspace_action = repository.root / ".github" / "actions" / "policy-guard"
        copy_action_modules(workspace_action)
        candidate_marker = base / "workspace-installer-ran.txt"
        (repository.root / "install.sh").write_text(
            f"#!/bin/sh\ntouch '{candidate_marker}'\n", encoding="utf-8"
        )
        run = run_fake_driver(
            base,
            repository,
            selection,
            FakeCliCase(overrides={"GITHUB_ACTION_PATH": str(workspace_action)}),
        )
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.installer_marker.exists())
        self.assertFalse(candidate_marker.exists())
        self.assertFalse(run.fixture.output_path.exists())
        self.assertIn(b"Action path must not be inside GITHUB_WORKSPACE", run.completed.stderr)

    def test_merge_parent_mismatch_fails_before_acquisition(self) -> None:
        base = self.temp_dir()
        repository = create_repository(base)
        base_oid = start_feature(repository)
        repository.write("README.md", "candidate\n")
        head_oid = repository.commit("candidate")
        single_parent = DriverSelection(base_oid, head_oid, head_oid, self.native)
        run = run_fake_driver(self.temp_dir(), repository, single_parent, FakeCliCase())
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.installer_marker.exists())
        self.assertFalse(run.fixture.output_path.exists())

        reversed_base = self.temp_dir()
        reversed_repository = create_repository(reversed_base)
        reversed_base_oid = start_feature(reversed_repository)
        reversed_repository.write("README.md", "candidate\n")
        reversed_head_oid = reversed_repository.commit("candidate")
        reversed_repository.git("merge", "--no-ff", "-m", "reversed merge", "main")
        reversed_candidate = reversed_repository.head()
        reversed = DriverSelection(
            reversed_base_oid, reversed_head_oid, reversed_candidate, self.native
        )
        reversed_run = run_fake_driver(
            self.temp_dir(), reversed_repository, reversed, FakeCliCase()
        )
        self.assertEqual(2, reversed_run.completed.returncode)
        self.assertFalse(reversed_run.fixture.installer_marker.exists())
        self.assertFalse(reversed_run.fixture.output_path.exists())

        merge_repository, merge_selection = self.boundary_selection(self.temp_dir())
        missing = DriverSelection(merge_selection.base, merge_selection.head, "f" * 40, self.native)
        missing_run = run_fake_driver(self.temp_dir(), merge_repository, missing, FakeCliCase())
        self.assertEqual(2, missing_run.completed.returncode)
        self.assertFalse(missing_run.fixture.installer_marker.exists())
        self.assertFalse(missing_run.fixture.output_path.exists())

    def test_unsupported_runner_context_fails_before_acquisition(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        overrides: list[tuple[str, Mapping[str, str]]] = [
            ("os", {"RUNNER_OS": "Darwin"}),
            ("arch", {"RUNNER_ARCH": "ARM64"}),
            ("environment", {"RUNNER_ENVIRONMENT": "self-hosted"}),
        ]
        for name, values in overrides:
            with self.subTest(name=name):
                run = run_fake_driver(
                    self.temp_dir(), repository, selection, FakeCliCase(overrides=values)
                )
                self.assertEqual(2, run.completed.returncode)
                self.assertFalse(run.fixture.installer_marker.exists())
                self.assertFalse(run.fixture.output_path.exists())

    def test_controls_map_to_exactly_one_argument_each(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        run = run_fake_driver(
            base,
            repository,
            selection,
            FakeCliCase(
                result=encode_json(valid_envelope(selection)),
                overrides={"VALADO_CONTROLS": "docs/My Policy.yaml\n"},
            ),
        )
        self.assertEqual(0, run.completed.returncode, run.completed.stderr)
        arguments = run.argv_path.read_text(encoding="utf-8").splitlines()
        indexes = [index for index, argument in enumerate(arguments) if argument == "--control"]
        self.assertEqual(1, len(indexes))
        self.assertEqual("docs/My Policy.yaml", arguments[indexes[0] + 1])

    def test_empty_interior_control_entry_fails_before_acquisition(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        run = run_fake_driver(
            base,
            repository,
            selection,
            FakeCliCase(overrides={"VALADO_CONTROLS": "go.mod\n\n.github/CODEOWNERS"}),
        )
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.installer_marker.exists())
        self.assertFalse(run.guard_marker.exists())
        self.assertFalse(run.fixture.output_path.exists())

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

    def test_typescript_inputs_map_to_verbatim_project_arguments(self) -> None:
        base = self.temp_dir()
        repository, selection = self.type_script_selection(base)
        run = run_fake_driver(
            base, repository, selection, FakeCliCase(result=encode_json(valid_envelope(selection)))
        )
        self.assertEqual(0, run.completed.returncode, run.completed.stderr)
        arguments = run.argv_path.read_text(encoding="utf-8").splitlines()
        self.assertEqual("typescript", arguments[arguments.index("--adapter") + 1])
        project_values = [
            arguments[index + 1]
            for index, argument in enumerate(arguments)
            if argument == "--project"
        ]
        self.assertEqual(["packages/a/tsconfig.json", "tsconfig.json"], project_values)
        for flag in ("--go-version", "--goos", "--goarch", "--cgo"):
            self.assertNotIn(flag, arguments)
        self.assertTrue(run.fixture.installer_marker.exists())

    def test_typescript_omitted_projects_use_the_declared_default(self) -> None:
        base = self.temp_dir()
        repository, boundary = self.boundary_selection(base)
        selection = DriverSelection(
            boundary.base,
            boundary.head,
            boundary.candidate,
            self.native,
            adapter="typescript",
            projects=(),
        )
        envelope = valid_envelope(selection, projects=("tsconfig.json",))
        run = run_fake_driver(
            base, repository, selection, FakeCliCase(result=encode_json(envelope))
        )
        self.assertEqual(0, run.completed.returncode, run.completed.stderr)
        arguments = run.argv_path.read_text(encoding="utf-8").splitlines()
        self.assertEqual("typescript", arguments[arguments.index("--adapter") + 1])
        self.assertNotIn("--project", arguments)

    def test_typescript_rejects_go_only_inputs_before_acquisition(self) -> None:
        base = self.temp_dir()
        repository, selection = self.type_script_selection(base)
        run = run_fake_driver(
            base,
            repository,
            selection,
            FakeCliCase(overrides={"VALADO_GOOS": "linux"}),
        )
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.installer_marker.exists())
        self.assertIn(b"Go-only inputs must be empty", run.completed.stderr)

    def test_go_requires_context_and_rejects_projects(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        for name, overrides in (
            ("missing go version", {"VALADO_GO_VERSION": ""}),
            ("projects", {"VALADO_PROJECTS": "tsconfig.json"}),
        ):
            with self.subTest(name=name):
                run = run_fake_driver(
                    self.temp_dir(), repository, selection, FakeCliCase(overrides=overrides)
                )
                self.assertEqual(2, run.completed.returncode)
                self.assertFalse(run.fixture.installer_marker.exists())

    def test_empty_interior_project_entry_fails_before_acquisition(self) -> None:
        base = self.temp_dir()
        repository, selection = self.type_script_selection(base)
        run = run_fake_driver(
            base,
            repository,
            selection,
            FakeCliCase(overrides={"VALADO_PROJECTS": "a/tsconfig.json\n\nb/tsconfig.json"}),
        )
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.installer_marker.exists())

    def test_typescript_context_contradictions_are_rejected(self) -> None:
        base = self.temp_dir()
        repository, selection = self.type_script_selection(base)
        cases: list[tuple[str, dict[str, object]]] = []
        envelope = valid_envelope(selection)
        context = cast(dict[str, object], envelope["context"])
        expected = cast(dict[str, object], context["expected"])
        expected["adapter"] = "typescript/v9"
        cases.append(("adapter", envelope))
        envelope = valid_envelope(selection)
        context = cast(dict[str, object], envelope["context"])
        expected = cast(dict[str, object], context["expected"])
        expected["projects"] = ["tsconfig.json"]
        cases.append(("projects", envelope))
        envelope = valid_envelope(selection)
        context = cast(dict[str, object], envelope["context"])
        observed = cast(dict[str, object], context["observed"])
        observed["buildId"] = "valado-typescript-collector/9.9.9"
        cases.append(("stable mismatch", envelope))
        envelope = valid_envelope(selection)
        context = cast(dict[str, object], envelope["context"])
        observed = cast(dict[str, object], context["observed"])
        del observed["candidate"]
        cases.append(("missing snapshot", envelope))
        envelope = valid_envelope(selection)
        context = cast(dict[str, object], envelope["context"])
        observed = cast(dict[str, object], context["observed"])
        baseline = cast(dict[str, object], observed["baseline"])
        baseline["requiredSource"] = "not-a-digest"
        cases.append(("digest", envelope))
        for name, payload in cases:
            with self.subTest(name=name):
                run = run_fake_driver(
                    self.temp_dir(), repository, selection, FakeCliCase(result=encode_json(payload))
                )
                self.assertEqual(2, run.completed.returncode)
                self.assertFalse(run.fixture.output_path.exists())

    def test_candidate_install_script_is_never_executed(self) -> None:
        base = self.temp_dir()
        repository = create_repository(base)
        candidate_marker = base / "candidate-installer-ran.txt"
        base_oid = start_feature(repository)
        repository.write("install.sh", f"#!/bin/sh\ntouch '{candidate_marker}'\n")
        repository.write("README.md", "candidate\n")
        repository.commit("candidate")
        head_oid, candidate = finish_feature(repository)
        selection = DriverSelection(base_oid, head_oid, candidate, self.native)
        run = run_fake_driver(
            self.temp_dir(),
            repository,
            selection,
            FakeCliCase(result=encode_json(valid_envelope(selection))),
        )
        self.assertEqual(0, run.completed.returncode, run.completed.stderr)
        self.assertTrue(run.fixture.installer_marker.exists())
        self.assertFalse(candidate_marker.exists())


if __name__ == "__main__":
    unittest.main()

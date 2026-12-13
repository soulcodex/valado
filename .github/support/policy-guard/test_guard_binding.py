"""Event, runner, control and fixture-isolation tests for the guard Action driver."""

from __future__ import annotations

import unittest
from pathlib import Path
from typing import Mapping

from test_guard_fixture_data import PASSTHROUGH_INSTALLER
from test_guard_fixtures import (
    DriverSelection,
    copy_action_modules,
    create_action_fixture,
    create_repository,
    finish_feature,
    start_feature,
)
from test_guard_runner import run_fake_driver
from test_guard_support import (
    FakeCliCase,
    encode_json,
    read_output_file,
    read_outputs,
    valid_envelope,
)
from test_guard_test_base import GuardDriverTestBase


class GuardDriverBindingTests(GuardDriverTestBase):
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
        workspace_action.mkdir(parents=True)
        copy_action_modules(repository.root / ".github" / "support" / "policy-guard")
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

    def test_two_complete_invocations_share_runner_temp_without_collision(self) -> None:
        base = self.temp_dir()
        repository, selection = self.boundary_selection(base)
        shared = base / "shared-runner-temp"
        shared.mkdir(mode=0o700)
        first_base = base / "first"
        second_base = base / "second"
        first_base.mkdir()
        second_base.mkdir()
        first = create_action_fixture(
            first_base, repository.root, PASSTHROUGH_INSTALLER, runner_temp=shared
        )
        second = create_action_fixture(
            second_base, repository.root, PASSTHROUGH_INSTALLER, runner_temp=shared
        )
        payload = encode_json(valid_envelope(selection))
        first_run = run_fake_driver(
            first_base, repository, selection, FakeCliCase(result=payload), fixture=first
        )
        second_run = run_fake_driver(
            second_base, repository, selection, FakeCliCase(result=payload), fixture=second
        )
        self.assertEqual(0, first_run.completed.returncode, first_run.completed.stderr)
        self.assertEqual(0, second_run.completed.returncode, second_run.completed.stderr)
        first_work = Path(read_output_file(first.prepare_output_path)["work-path"])
        second_work = Path(read_output_file(second.prepare_output_path)["work-path"])
        self.assertNotEqual(first_work, second_work)
        self.assertTrue(first_work.is_dir())
        self.assertTrue(second_work.is_dir())
        self.assertTrue(first_work.is_relative_to(shared))
        self.assertTrue(second_work.is_relative_to(shared))
        self.assertNotEqual(
            read_outputs(first).get("result-path"), read_outputs(second).get("result-path")
        )
        self.assertEqual("implementation", read_outputs(first).get("classification"))
        self.assertEqual("implementation", read_outputs(second).get("classification"))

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

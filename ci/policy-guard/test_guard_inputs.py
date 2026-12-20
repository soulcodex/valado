"""Action input mapping tests for policy guard adapter selection."""

from __future__ import annotations

import unittest
from typing import cast

from test_guard_fixture_data import PASSTHROUGH_INSTALLER
from test_guard_fixtures import DriverSelection
from test_guard_runner import run_fake_driver
from test_guard_support import FakeCliCase, encode_json, valid_envelope
from test_guard_test_base import GuardDriverTestBase


class GuardDriverInputTests(GuardDriverTestBase):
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

    def test_typescript_expected_build_identity_follows_selected_release(self) -> None:
        for cli_version in ("v0.1.0", "v2.4.6"):
            with self.subTest(cli_version=cli_version):
                base = self.temp_dir()
                repository, boundary = self.boundary_selection(base)
                selection = DriverSelection(
                    boundary.base,
                    boundary.head,
                    boundary.candidate,
                    self.native,
                    cli_version=cli_version,
                    adapter="typescript",
                    projects=("tsconfig.json",),
                )
                installer = PASSTHROUGH_INSTALLER.replace("v0.1.0", cli_version)
                run = run_fake_driver(
                    base,
                    repository,
                    selection,
                    FakeCliCase(
                        result=encode_json(valid_envelope(selection)),
                        reported_version=cli_version,
                        installer=installer,
                    ),
                )
                self.assertEqual(0, run.completed.returncode, run.completed.stderr)

    def test_typescript_wrong_collector_cohort_is_rejected(self) -> None:
        base = self.temp_dir()
        repository, boundary = self.boundary_selection(base)
        selection = DriverSelection(
            boundary.base,
            boundary.head,
            boundary.candidate,
            self.native,
            cli_version="v2.4.6",
            adapter="typescript",
            projects=("tsconfig.json",),
        )
        envelope = valid_envelope(selection)
        context = cast(dict[str, object], envelope["context"])
        expected = cast(dict[str, object], context["expected"])
        observed = cast(dict[str, object], context["observed"])
        expected["buildId"] = "valado-typescript-collector/0.1.0"
        observed["buildId"] = "valado-typescript-collector/0.1.0"
        installer = PASSTHROUGH_INSTALLER.replace("v0.1.0", "v2.4.6")
        run = run_fake_driver(
            base,
            repository,
            selection,
            FakeCliCase(
                result=encode_json(envelope),
                reported_version="v2.4.6",
                installer=installer,
            ),
        )
        self.assertEqual(2, run.completed.returncode)
        self.assertFalse(run.fixture.output_path.exists())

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
        expected["profile"] = "oxc-static-v2"
        cases.append(("old profile", envelope))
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


if __name__ == "__main__":
    unittest.main()

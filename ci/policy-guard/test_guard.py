"""Boundary tests for policy guard Action acquisition and result handling."""

from __future__ import annotations

import unittest
from typing import cast

from test_guard_fixture_data import EMPTY_INSTALLER, FAILING_INSTALLER
from test_guard_runner import run_fake_driver
from test_guard_support import (
    DriverSelection,
    FakeCliCase,
    encode_json,
    evidence_directory,
    read_outputs,
    valid_envelope,
)
from test_guard_test_base import GuardDriverTestBase


def contradiction_payloads(selection: DriverSelection) -> list[tuple[str, bytes]]:
    cases: list[tuple[str, bytes]] = []
    envelope = valid_envelope(selection)
    envelope["result"] = "violation"
    cases.append(("result not pass", encode_json(envelope)))
    envelope = valid_envelope(selection)
    wrong_result: list[str] = []
    envelope["result"] = wrong_result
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


class GuardDriverBoundaryTests(GuardDriverTestBase):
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


if __name__ == "__main__":
    unittest.main()

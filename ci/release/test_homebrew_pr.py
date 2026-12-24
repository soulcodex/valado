"""Behavior tests for captured Homebrew tap pull request admission."""

from __future__ import annotations

import contextlib
import io
import json
import unittest
from typing import cast

import homebrew_release
from test_release_support import temporary_root

TAG = "v0.1.0"
VERSION = "0.1.0"
SHA = "a" * 40
OTHER_SHA = "b" * 40
HEAD_SHA = "c" * 40
MERGE_SHA = "d" * 40
TAP_REPOSITORY = "soulcodex/homebrew-tap"
APP_SLUG = "valado-automation"
AUTHOR = f"{APP_SLUG}[bot]"
BRANCH = f"valado-release-{TAG}"
TITLE = f"valado {VERSION}"
RUN_URL = "https://github.com/soulcodex/valado/actions/runs/123"
BODY = f"Release: {TAG}\nSource: {SHA}\nRun: {RUN_URL}\n"
TARGETS = ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64")
FORMULAS = ("valado", "valado-typescript")
MERGED_AT = "2026-12-15T00:00:00Z"


def formula_text(formula: str, version: str) -> str:
    lines = ["class Fixture < Formula"]
    for target in TARGETS:
        name = f"{formula}_{version}_{target}.tar.gz"
        url = f"https://github.com/soulcodex/valado/releases/download/v{version}/{name}"
        lines.append(f'      url "{url}"')
    lines.append("end")
    return "\n".join(lines) + "\n"


def pull_record(**overrides: object) -> dict[str, object]:
    record: dict[str, object] = {
        "number": 7,
        "state": "open",
        "merged": False,
        "merged_at": None,
        "head": {"ref": BRANCH, "sha": HEAD_SHA, "repo": {"full_name": TAP_REPOSITORY}},
        "base": {"ref": "main", "repo": {"full_name": TAP_REPOSITORY}},
        "user": {"login": AUTHOR},
        "title": TITLE,
        "body": BODY,
        "draft": False,
        "changed_files": 2,
    }
    record.update(overrides)
    return record


def nested(record: dict[str, object], key: str) -> dict[str, object]:
    value = record[key]
    if not isinstance(value, dict):
        raise AssertionError(f"expected nested object for {key}")
    return cast(dict[str, object], value)


def file_record(name: str, *, status: str = "modified") -> dict[str, object]:
    return {"filename": name, "status": status}


def files_payload(*extra: str) -> list[list[dict[str, object]]]:
    names = ["Formula/valado.rb", "Formula/valado-typescript.rb", *extra]
    return [[file_record(name) for name in names]]


def release_payload() -> list[dict[str, object]]:
    record: dict[str, object] = {"id": 1, "tag_name": TAG, "draft": False}
    record.update(prerelease=False, target_commitish=SHA)
    return [record]


class HomebrewPullRequestTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = temporary_root(self)
        self.captures = self.root / "captures"
        self.captures.mkdir()
        self.candidate = self.root / "candidate"
        self.main = self.root / "main"
        for tap, version in ((self.candidate, VERSION), (self.main, "0.0.9")):
            for formula in FORMULAS:
                path = tap / "Formula" / f"{formula}.rb"
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(formula_text(formula, version), encoding="utf-8")
        self.releases = self.root / "releases.json"
        self.releases.write_text(json.dumps(release_payload()), encoding="utf-8")

    def write_json(self, name: str, value: object) -> None:
        (self.captures / name).write_text(json.dumps(value), encoding="utf-8")

    def write_text(self, name: str, value: str) -> None:
        (self.captures / name).write_text(value, encoding="utf-8")

    def set_main_version(self, version: str, *, suffix: str = "") -> None:
        for formula in FORMULAS:
            path = self.main / "Formula" / f"{formula}.rb"
            path.write_text(formula_text(formula, version) + suffix, encoding="utf-8")

    def tap_args(self, mode: str, *extra: str) -> list[str]:
        base = ["--mode", mode, "--tag", TAG, "--sha", SHA, "--app-slug", APP_SLUG]
        return [*base, "--captures", str(self.captures), *extra]

    def admission_args(self) -> list[str]:
        return self.tap_args(
            "pr-admit",
            "--releases",
            str(self.releases),
            "--candidate-tap",
            str(self.candidate),
            "--tap-main",
            str(self.main),
        )

    def readback_args(self) -> list[str]:
        return self.tap_args(
            "readback",
            "--candidate-tap",
            str(self.candidate),
            "--expected-head",
            HEAD_SHA,
            "--merge-sha",
            MERGE_SHA,
            "--pr-number",
            "7",
        )

    def run_cli(self, *arguments: str) -> tuple[int, str, str]:
        stdout = io.StringIO()
        stderr = io.StringIO()
        with contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
            code = homebrew_release.main(list(arguments))
        return code, stdout.getvalue(), stderr.getvalue()

    def assert_succeeded(self, result: tuple[int, str, str], message: str) -> None:
        code, stdout, stderr = result
        self.assertEqual(code, 0, stderr)
        self.assertEqual(stdout.strip(), message)

    def assert_failed(self, result: tuple[int, str, str], message: str) -> None:
        code, _, stderr = result
        self.assertNotEqual(code, 0)
        self.assertIn(message, stderr)

    def prepare_preflight(self, pulls: list[dict[str, object]], branch_head: str | None) -> None:
        self.write_json("pulls.json", [pulls])
        refs = "" if branch_head is None else f"{branch_head}\trefs/heads/{BRANCH}\n"
        self.write_text("branch-refs.txt", refs)

    def prepare_admission(
        self,
        pull: dict[str, object] | None = None,
        *,
        files: object | None = None,
        branch_head: str | None = HEAD_SHA,
    ) -> None:
        record = pull_record() if pull is None else pull
        self.write_json("pulls.json", [[record]])
        self.write_json("pr.json", record)
        self.write_json("pr-files.json", files_payload() if files is None else files)
        self.prepare_preflight([record], branch_head)
        self.write_text("main-sha.txt", f"{OTHER_SHA}\n")
        for formula in FORMULAS:
            self.write_text(f"pr-formula-{formula}.rb", formula_text(formula, VERSION))

    def prepare_readback(self, pull: dict[str, object]) -> None:
        self.write_json("readback-pr.json", pull)
        for formula in FORMULAS:
            self.write_text(f"squash-formula-{formula}.rb", formula_text(formula, VERSION))

    def reject_admission(self, pull: dict[str, object], message: str) -> None:
        self.prepare_admission(pull)
        self.assert_failed(self.run_cli(*self.admission_args()), message)

    def test_open_owned_pr_admitted_while_unrelated_tap_main_changes(self) -> None:
        self.prepare_admission()
        (self.main / "Formula" / "other.rb").write_text("unrelated\n", encoding="utf-8")
        result = self.run_cli(*self.admission_args())
        self.assert_succeeded(result, f"merge 7 {HEAD_SHA}")

    def test_preflight_reuses_create_and_refuses_invalid_pull_states(self) -> None:
        self.prepare_preflight([pull_record()], HEAD_SHA)
        result = self.run_cli(*self.tap_args("pr-preflight"))
        self.assert_succeeded(result, "inspect 7")
        self.prepare_preflight([], None)
        result = self.run_cli(*self.tap_args("pr-preflight"))
        self.assert_succeeded(result, "create")
        self.prepare_preflight([], HEAD_SHA)
        self.assert_failed(self.run_cli(*self.tap_args("pr-preflight")), "exists without")
        self.prepare_preflight([pull_record(), pull_record(number=8)], HEAD_SHA)
        self.assert_failed(self.run_cli(*self.tap_args("pr-preflight")), "more than one pull")
        closed = pull_record(state="closed", merged=False, merged_at=None)
        self.prepare_preflight([closed], HEAD_SHA)
        self.assert_failed(self.run_cli(*self.tap_args("pr-preflight")), "closed without being")

    def test_creation_response_number_routes_without_list_discovery(self) -> None:
        creation = pull_record()
        del creation["draft"]
        self.write_json("create.json", creation)
        self.prepare_preflight([], HEAD_SHA)
        self.assert_succeeded(self.run_cli(*self.tap_args("pr-creation")), "created 7")
        self.write_json("create.json", pull_record(number=0))
        self.assert_failed(
            self.run_cli(*self.tap_args("pr-creation")),
            "creation response has no positive integer number",
        )

    def test_identity_mismatches_are_refused(self) -> None:
        cases: list[tuple[dict[str, object], str]] = []
        head_repo = pull_record()
        nested(nested(head_repo, "head"), "repo")["full_name"] = "other/repo"
        cases.append((head_repo, "head repository is not"))
        base_repo = pull_record()
        nested(nested(base_repo, "base"), "repo")["full_name"] = "other/repo"
        cases.append((base_repo, "base repository is not"))
        base_ref = pull_record()
        nested(base_ref, "base")["ref"] = "develop"
        cases.append((base_ref, "base ref is not main"))
        head_ref = pull_record()
        nested(head_ref, "head")["ref"] = "other-branch"
        cases.append((head_ref, "head ref does not match"))
        author = pull_record()
        nested(author, "user")["login"] = "other[bot]"
        cases.append((author, "author does not match"))
        title = pull_record(title="other")
        cases.append((title, "title does not match"))
        body = pull_record(body=BODY.replace(SHA, OTHER_SHA))
        cases.append((body, "released source commit"))
        cases.append((pull_record(draft=True), "must not be a draft"))
        for record, message in cases:
            with self.subTest(message=message):
                self.reject_admission(record, message)

    def test_branch_file_and_formula_mismatches_are_refused(self) -> None:
        self.prepare_admission(branch_head=OTHER_SHA)
        self.assert_failed(self.run_cli(*self.admission_args()), "branch head does not match")
        self.prepare_admission(files=files_payload("Formula/other.rb"))
        self.assert_failed(self.run_cli(*self.admission_args()), "unexpected path")
        self.prepare_admission()
        self.write_text("pr-formula-valado.rb", "tampered\n")
        self.assert_failed(self.run_cli(*self.admission_args()), "formula bytes do not match")

    def test_downgrade_and_same_version_conflict_are_refused(self) -> None:
        self.set_main_version("0.2.0")
        self.prepare_admission()
        self.assert_failed(self.run_cli(*self.admission_args()), "newer than release 0.1.0")
        self.set_main_version(VERSION, suffix="# conflict\n")
        self.prepare_admission()
        self.assert_failed(self.run_cli(*self.admission_args()), "already has version 0.1.0")

    def test_merged_pull_request_is_noop_only_with_current_formula_bytes(self) -> None:
        self.set_main_version(VERSION)
        merged = pull_record(state="closed", merged=True, merged_at=MERGED_AT)
        self.prepare_admission(merged)
        self.assert_succeeded(self.run_cli(*self.admission_args()), f"noop 7 {HEAD_SHA}")
        self.set_main_version("0.0.9")
        self.prepare_admission(merged)
        self.assert_failed(
            self.run_cli(*self.admission_args()), "does not match current tap formulas"
        )

    def test_merge_response_accepts_only_merged_squash_commit(self) -> None:
        for merge_sha in (MERGE_SHA, "e" * 64):
            self.write_json("merge.json", {"merged": True, "sha": merge_sha, "message": "ok"})
            result = self.run_cli(*self.tap_args("merge-response"))
            self.assert_succeeded(result, f"merge-sha {merge_sha}")
        self.write_json("merge.json", {"merged": False, "sha": MERGE_SHA, "message": "unmergeable"})
        self.assert_failed(self.run_cli(*self.tap_args("merge-response")), "merge was not accepted")
        self.write_json("merge.json", {"merged": True, "sha": "not-a-sha", "message": "ok"})
        self.assert_failed(self.run_cli(*self.tap_args("merge-response")), "squash commit is not")

    def test_readback_requires_merged_pr_and_squash_formula_bytes(self) -> None:
        merged = pull_record(state="closed", merged=True, merged_at=MERGED_AT)
        self.prepare_readback(merged)
        self.assert_succeeded(
            self.run_cli(*self.readback_args()), f"merged 7 {MERGE_SHA} {HEAD_SHA}"
        )
        for formula in FORMULAS:
            self.prepare_readback(merged)
            self.write_text(f"squash-formula-{formula}.rb", "tampered\n")
            self.assert_failed(self.run_cli(*self.readback_args()), "formula bytes do not match")
        nested(merged, "head")["sha"] = OTHER_SHA
        wrong_number = pull_record(state="closed", merged=True, merged_at=MERGED_AT, number=8)
        for record, message in (
            (wrong_number, "does not match the admitted pull request"),
            (pull_record(), "does not match the admitted pull request"),
            (merged, "does not match the admitted head"),
        ):
            with self.subTest(message=message):
                self.prepare_readback(record)
                self.assert_failed(self.run_cli(*self.readback_args()), message)

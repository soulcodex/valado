#!/usr/bin/env python3
"""Render one Valado Homebrew formula from one verified release family.

The tap workflow owns clone, commit, branch, pull request, and merge. This
updater owns strict input checks, current-version decisions, deterministic
formula rendering, and one local file write under the caller-owned tap checkout.
"""

from __future__ import annotations

import argparse
import os
import re
import sys
import tempfile
from pathlib import Path

from release_bundle import (
    ARCHIVE_TARGETS,
    MANIFEST_NAME,
    SIGNATURE_NAME,
    TYPESCRIPT_MANIFEST_NAME,
    TYPESCRIPT_SIGNATURE_NAME,
    bundle_entries,
    expected_archive_names,
    expected_typescript_archive_names,
    require_entry_set,
    verify_manifest,
    verify_typescript_archives,
)
from release_typescript_archive import TYPESCRIPT_TARGETS, verify_typescript_family
from verification_support import VerificationError, fail, sha256_file

RELEASE_REPOSITORY = "soulcodex/valado"
RELEASE_BASE_URL = f"https://github.com/{RELEASE_REPOSITORY}/releases/download"
CORE_FORMULA = "valado"
TYPESCRIPT_FORMULA = "valado-typescript"
FORMULA_NAMES = (CORE_FORMULA, TYPESCRIPT_FORMULA)
TEMPLATE_PATHS = {
    CORE_FORMULA: Path(__file__).with_name("homebrew-formula.rb.tmpl"),
    TYPESCRIPT_FORMULA: Path(__file__).with_name("homebrew-typescript-formula.rb.tmpl"),
}

VERSION_TEXT = r"(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)"
TAG_PATTERN = re.compile(rf"^v(?P<version>{VERSION_TEXT})$")
PLACEHOLDER_PATTERN = re.compile(r"\{\{[A-Z0-9_]+\}\}")


class TapArguments:
    bundle: Path
    tag: str
    formula: str
    tap_root: Path


def canonical_version(tag: str) -> str:
    match = TAG_PATTERN.fullmatch(tag)
    if match is None:
        fail(f"release tag is not a strict canonical vX.Y.Z tag: {tag!r}")
    return match.group("version")


def formula_path(formula: str) -> Path:
    return Path("Formula") / f"{formula}.rb"


def formula_targets(formula: str) -> tuple[str, ...]:
    if formula == TYPESCRIPT_FORMULA:
        return tuple(TYPESCRIPT_TARGETS)
    return ARCHIVE_TARGETS


def formula_url_pattern(formula: str) -> re.Pattern[str]:
    prefix = re.escape(formula)
    targets = "|".join(formula_targets(formula))
    return re.compile(
        rf'^      url "{re.escape(RELEASE_BASE_URL)}/v(?P<tag>{VERSION_TEXT})/'
        rf"{prefix}_(?P<version>{VERSION_TEXT})_(?P<target>{targets})"
        r'\.tar\.gz"$',
        re.MULTILINE,
    )


def verified_typescript_digests(bundle: Path, tag: str) -> dict[str, str]:
    version = canonical_version(tag)
    archives = expected_typescript_archive_names(tag)
    expected_names = set(archives) | {TYPESCRIPT_MANIFEST_NAME, TYPESCRIPT_SIGNATURE_NAME}
    require_entry_set(
        bundle_entries(bundle),
        expected_names,
        "typescript release bundle does not contain exactly six expected files",
    )
    manifest_digests = verify_manifest(bundle, archives, TYPESCRIPT_MANIFEST_NAME)
    facts, digests = verify_typescript_archives(bundle, archives, manifest_digests, version)
    verify_typescript_family(facts, None)
    return digests


def verified_digests(bundle: Path, tag: str, formula: str) -> dict[str, str]:
    if formula == TYPESCRIPT_FORMULA:
        return verified_typescript_digests(bundle, tag)
    archives = expected_archive_names(tag)
    expected_names = set(archives) | {MANIFEST_NAME, SIGNATURE_NAME}
    require_entry_set(
        bundle_entries(bundle),
        expected_names,
        "release bundle does not contain exactly six expected files",
    )
    manifest_digests = verify_manifest(bundle, archives)
    digests: dict[str, str] = {}
    for name in archives:
        actual = sha256_file(bundle / name)
        if actual != manifest_digests[name]:
            fail(f"archive digest does not match the checksum manifest: {name}")
        digests[name] = actual
    return digests


def formula_values(formula: str, tag: str, version: str, digests: dict[str, str]) -> dict[str, str]:
    values: dict[str, str] = {}
    for target in formula_targets(formula):
        name = f"{formula}_{version}_{target}.tar.gz"
        values[f"URL_{target.upper()}"] = f"{RELEASE_BASE_URL}/{tag}/{name}"
        values[f"SHA256_{target.upper()}"] = digests[name]
    return values


def render_formula(formula: str, tag: str, version: str, digests: dict[str, str]) -> str:
    template = TEMPLATE_PATHS[formula].read_text(encoding="utf-8")
    values = formula_values(formula, tag, version, digests)
    rendered = template
    for name in sorted(values):
        token = f"{{{{{name}}}}}"
        if token not in rendered:
            fail(f"formula template is missing placeholder: {name}")
        rendered = rendered.replace(token, values[name])
    unexpected = sorted(set(PLACEHOLDER_PATTERN.findall(rendered)))
    if unexpected:
        fail(f"formula template contains unknown placeholders: {unexpected}")
    return rendered


def read_existing(path: Path) -> bytes | None:
    if path.is_symlink():
        fail(f"formula path is a symlink: {path}")
    if not path.exists():
        return None
    if not path.is_file():
        fail(f"formula path is not a regular file: {path}")
    return path.read_bytes()


def existing_version(formula: str, data: bytes) -> str:
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:
        fail("existing formula is not valid UTF-8")
    matches = list(formula_url_pattern(formula).finditer(text))
    targets = formula_targets(formula)
    if len(matches) != len(targets):
        fail("existing formula must contain exactly four canonical release URLs")
    tags = {match.group("tag") for match in matches}
    versions = {match.group("version") for match in matches}
    found_targets = {match.group("target") for match in matches}
    if len(tags) != 1 or tags != versions or found_targets != set(targets):
        fail("existing formula release URLs must share one canonical tag, version, and target set")
    return versions.pop()


def version_key(version: str) -> tuple[int, int, int]:
    parts = version.split(".")
    return int(parts[0]), int(parts[1]), int(parts[2])


def formula_action(path: Path, formula: str, version: str, data: bytes) -> str:
    existing = read_existing(path)
    if existing is None:
        return "created"
    current = existing_version(formula, existing)
    candidate_key = version_key(version)
    current_key = version_key(current)
    if candidate_key < current_key:
        fail(f"tap formula version {current} is newer than release {version}")
    if candidate_key == current_key:
        if existing != data:
            fail(f"tap formula already has version {version} with different content")
        return "unchanged"
    return "updated"


def update_formula(path: Path, formula: str, version: str, content: str) -> str:
    data = content.encode("utf-8")
    action = formula_action(path, formula, version, data)
    if action != "unchanged":
        write_formula(path, data)
    return action


def write_formula(path: Path, content: bytes) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    descriptor, temporary_name = tempfile.mkstemp(prefix=f".{path.name}.", dir=path.parent)
    temporary = Path(temporary_name)
    try:
        with os.fdopen(descriptor, "wb") as output:
            output.write(content)
        os.chmod(temporary, 0o644)
        os.replace(temporary, path)
    finally:
        temporary.unlink(missing_ok=True)


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--bundle", type=Path, required=True, help="verified published release family directory"
    )
    parser.add_argument("--tag", required=True, help="strict canonical release tag vX.Y.Z")
    parser.add_argument(
        "--formula",
        choices=FORMULA_NAMES,
        default=CORE_FORMULA,
        help="formula to render from its matching release family",
    )
    parser.add_argument(
        "--tap-root", type=Path, required=True, help="tap checkout receiving one formula"
    )
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv, namespace=TapArguments())
    try:
        version = canonical_version(args.tag)
        digests = verified_digests(args.bundle, args.tag, args.formula)
        content = render_formula(args.formula, args.tag, version, digests)
        path = formula_path(args.formula)
        action = update_formula(args.tap_root / path, args.formula, version, content)
        print(f"{action} {path.as_posix()} {version}")
        return 0
    except VerificationError as error:
        print(f"homebrew_tap.py: {error}", file=sys.stderr)
    except OSError as error:
        print(f"homebrew_tap.py: required file failed: {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main())

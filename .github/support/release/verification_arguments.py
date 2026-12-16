"""Parser-owned, command-specific inputs for the read-only release verifier."""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
from typing import Literal, Protocol

from release_gpg import GpgCaptures

DEFAULT_PUBLIC_KEY = Path("release/public.asc")
RELEASE_ID_ERROR = "release ID must be a positive integer"
LOCAL_COMMANDS = frozenset({"signing-key", "snapshot", "typescript-snapshot"})
FAMILY_COMMANDS = frozenset({"cohort", "bundle", "typescript-bundle"})


class AddParser(Protocol):
    def __call__(self, name: str, *, help: str) -> argparse.ArgumentParser: ...


@dataclass(frozen=True, slots=True)
class SigningArguments:
    gpg: GpgCaptures


@dataclass(frozen=True, slots=True)
class SnapshotArguments:
    command: Literal["snapshot", "typescript-snapshot"]
    bundle: Path


@dataclass(frozen=True, slots=True)
class CohortArguments:
    tag: str
    sha: str
    root: Path


@dataclass(frozen=True, slots=True)
class SignedBundleArguments:
    tag: str
    sha: str
    bundle: Path
    gpg: GpgCaptures


@dataclass(frozen=True, slots=True)
class BundleArguments(SignedBundleArguments):
    typescript_family: Path | None


@dataclass(frozen=True, slots=True)
class TypeScriptBundleArguments(SignedBundleArguments):
    pass


@dataclass(frozen=True, slots=True)
class DraftArguments:
    tag: str
    sha: str
    release_id: int | None
    captures: Path
    select_only: bool


@dataclass(frozen=True, slots=True)
class RemoteArguments(BundleArguments):
    command: Literal["uploaded", "published"]
    release_id: int
    captures: Path


type LocalArguments = SigningArguments | SnapshotArguments
type FamilyArguments = CohortArguments | BundleArguments | TypeScriptBundleArguments
type VerifyCommand = LocalArguments | FamilyArguments | DraftArguments | RemoteArguments


def positive_release_id(value: str) -> int:
    try:
        parsed = int(value)
    except ValueError as error:
        raise argparse.ArgumentTypeError(RELEASE_ID_ERROR) from error
    if parsed <= 0:
        raise argparse.ArgumentTypeError(RELEASE_ID_ERROR)
    return parsed


def add_local_parsers(add: AddParser) -> None:
    signing = add("signing-key", help="verify captured isolated signing key records")
    signing.add_argument("--public-key", type=Path, default=DEFAULT_PUBLIC_KEY)
    signing.add_argument("--captures", type=Path, required=True)
    snapshot = add("snapshot", help="verify an unsigned local snapshot directory")
    snapshot.add_argument("--bundle", type=Path, required=True)
    typescript_snapshot = add(
        "typescript-snapshot", help="verify an unsigned TypeScript collector snapshot directory"
    )
    typescript_snapshot.add_argument("--bundle", type=Path, required=True)


def add_family_parsers(add: AddParser) -> None:
    cohort = add("cohort", help="verify the release source cohort")
    cohort.add_argument("--tag", required=True)
    cohort.add_argument("--sha", required=True)
    cohort.add_argument("--root", type=Path, default=Path("."))
    bundle = add("bundle", help="verify the retained local bundle")
    bundle.add_argument("--bundle", type=Path, required=True)
    bundle.add_argument("--tag", required=True)
    bundle.add_argument("--sha", required=True)
    bundle.add_argument("--typescript-family", type=Path)
    bundle.add_argument("--public-key", type=Path, default=DEFAULT_PUBLIC_KEY)
    bundle.add_argument("--gpg-captures", type=Path, required=True)
    typescript_bundle = add("typescript-bundle", help="verify the retained TypeScript family")
    typescript_bundle.add_argument("--bundle", type=Path, required=True)
    typescript_bundle.add_argument("--tag", required=True)
    typescript_bundle.add_argument("--sha", required=True)
    typescript_bundle.add_argument("--public-key", type=Path, default=DEFAULT_PUBLIC_KEY)
    typescript_bundle.add_argument("--gpg-captures", type=Path, required=True)


def add_remote_parsers(add: AddParser) -> None:
    draft = add("draft", help="verify the empty draft release and print its ID")
    draft.add_argument("--tag", required=True)
    draft.add_argument("--sha", required=True)
    draft.add_argument("--release-id", type=positive_release_id)
    draft.add_argument("--captures", type=Path, required=True)
    draft.add_argument("--select-only", action="store_true")
    for name, help_text in (
        ("uploaded", "verify uploaded draft assets"),
        ("published", "verify the published release"),
    ):
        remote = add(name, help=help_text)
        remote.add_argument("--bundle", type=Path, required=True)
        remote.add_argument("--tag", required=True)
        remote.add_argument("--sha", required=True)
        remote.add_argument("--release-id", type=positive_release_id, required=True)
        remote.add_argument("--captures", type=Path, required=True)
        remote.add_argument("--gpg-captures", type=Path, required=True)
        remote.add_argument("--typescript-family", type=Path)
        remote.add_argument("--public-key", type=Path, default=DEFAULT_PUBLIC_KEY)


def build_parser(description: str | None) -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=description)
    subparsers = parser.add_subparsers(dest="command", required=True)
    add_local_parsers(subparsers.add_parser)
    add_family_parsers(subparsers.add_parser)
    add_remote_parsers(subparsers.add_parser)
    return parser


def local_arguments(values: dict[str, object]) -> LocalArguments:
    match values:
        case {
            "command": "signing-key",
            "captures": Path() as captures,
            "public_key": Path() as public_key,
        }:
            return SigningArguments(GpgCaptures(captures, public_key))
        case {
            "command": ("snapshot" | "typescript-snapshot") as command,
            "bundle": Path() as bundle,
        }:
            return SnapshotArguments(command, bundle)
    raise TypeError("local verifier parser produced invalid arguments")


def family_arguments(values: dict[str, object]) -> FamilyArguments:
    match values:
        case {"command": "cohort", "tag": str(tag), "sha": str(sha), "root": Path() as root}:
            return CohortArguments(tag, sha, root)
        case {
            "tag": str(tag),
            "sha": str(sha),
            "bundle": Path() as bundle,
            "gpg_captures": Path() as captures,
            "public_key": Path() as public_key,
        }:
            gpg = GpgCaptures(captures, public_key)
            if values["command"] == "typescript-bundle":
                return TypeScriptBundleArguments(tag, sha, bundle, gpg)
            family = values.get("typescript_family")
            if family is None or isinstance(family, Path):
                return BundleArguments(tag, sha, bundle, gpg, family)
    raise TypeError("family verifier parser produced invalid arguments")


def remote_arguments(values: dict[str, object]) -> DraftArguments | RemoteArguments:
    match values:
        case {
            "command": "draft",
            "tag": str(tag),
            "sha": str(sha),
            "release_id": (int() | None) as release_id,
            "captures": Path() as captures,
            "select_only": bool(select_only),
        }:
            return DraftArguments(tag, sha, release_id, captures, select_only)
        case {
            "command": ("uploaded" | "published") as command,
            "tag": str(tag),
            "sha": str(sha),
            "release_id": int(release_id),
            "captures": Path() as captures,
            "bundle": Path() as bundle,
            "gpg_captures": Path() as gpg_captures,
            "public_key": Path() as public_key,
            "typescript_family": (Path() | None) as family,
        }:
            return RemoteArguments(
                tag=tag,
                sha=sha,
                bundle=bundle,
                gpg=GpgCaptures(gpg_captures, public_key),
                typescript_family=family,
                command=command,
                release_id=release_id,
                captures=captures,
            )
    raise TypeError("remote verifier parser produced invalid arguments")


def parse_arguments(argv: list[str] | None, description: str | None) -> VerifyCommand:
    values: dict[str, object] = vars(build_parser(description).parse_args(argv))
    if values["command"] in LOCAL_COMMANDS:
        return local_arguments(values)
    if values["command"] in FAMILY_COMMANDS:
        return family_arguments(values)
    return remote_arguments(values)

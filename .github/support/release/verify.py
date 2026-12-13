#!/usr/bin/env python3
"""Read-only release and snapshot verification gate.

The release workflow calls this script before retaining a build bundle, before
uploading draft assets, after uploading, and after publishing. A local operator
can verify an unsigned snapshot with the same archive gate. It never writes
to GitHub, never obtains secrets, and fails closed on ambiguous input.
"""

from __future__ import annotations

import argparse
import sys
from collections.abc import Callable
from pathlib import Path

from release_bundle import (
    verify_bundle,
    verify_release,
    verify_snapshot,
    verify_typescript_bundle,
    verify_typescript_snapshot,
)
from release_contract import validate_tag_sha, verify_source_cohort
from release_github import (
    DRAFT_PHASE,
    PUBLISHED_PHASE,
    UPLOADED_PHASE,
    ReleaseIdentity,
    release_capture,
    select_draft_release,
    verify_release_state,
)
from release_gpg import GpgCaptures, verify_signing_key
from verification_support import VerificationError

DEFAULT_PUBLIC_KEY = Path("release/public.asc")
RELEASE_ID_ERROR = "release ID must be a positive integer"
LOCAL_COMMANDS = frozenset({"signing-key", "snapshot", "typescript-snapshot"})
LOCAL_FAMILY_COMMANDS = frozenset({"cohort", "bundle", "typescript-bundle"})


AddParser = Callable[..., argparse.ArgumentParser]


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


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    subparsers = parser.add_subparsers(dest="command", required=True)
    add_local_parsers(subparsers.add_parser)
    add_family_parsers(subparsers.add_parser)
    add_remote_parsers(subparsers.add_parser)
    return parser


def run_local(args: argparse.Namespace) -> None:
    if args.command == "signing-key":
        verify_signing_key(GpgCaptures(args.captures, args.public_key))
    elif args.command == "snapshot":
        verify_snapshot(args.bundle)
    else:
        verify_typescript_snapshot(args.bundle)


def run_family(args: argparse.Namespace) -> None:
    if args.command == "cohort":
        verify_source_cohort(args.tag, args.root)
    elif args.command == "typescript-bundle":
        verify_typescript_bundle(
            args.bundle,
            args.tag,
            GpgCaptures(args.gpg_captures, args.public_key),
            args.sha,
        )
    elif args.typescript_family is None:
        verify_bundle(args.bundle, args.tag, GpgCaptures(args.gpg_captures, args.public_key))
    else:
        verify_release(
            args.bundle,
            args.typescript_family,
            args.tag,
            args.sha,
            GpgCaptures(args.gpg_captures, args.public_key),
        )


def remote_digests(args: argparse.Namespace) -> dict[str, str]:
    captures = GpgCaptures(args.gpg_captures, args.public_key)
    if args.typescript_family is None:
        return verify_bundle(args.bundle, args.tag, captures)
    return verify_release(args.bundle, args.typescript_family, args.tag, args.sha, captures)


def run_remote(args: argparse.Namespace) -> None:
    identity = ReleaseIdentity(args.tag, args.sha, args.release_id)
    captures = release_capture(args.captures)
    if args.command == "draft":
        if args.select_only:
            print(select_draft_release(captures, args.tag, args.sha))
            return
        release_id = verify_release_state(captures, identity, phase=DRAFT_PHASE, digests=None)
        print(release_id)
        return
    phase = UPLOADED_PHASE if args.command == "uploaded" else PUBLISHED_PHASE
    verify_release_state(captures, identity, phase=phase, digests=remote_digests(args))


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    try:
        if args.command in LOCAL_COMMANDS:
            run_local(args)
            return 0
        validate_tag_sha(args.tag, args.sha)
        if args.command in LOCAL_FAMILY_COMMANDS:
            run_family(args)
        else:
            run_remote(args)
        return 0
    except VerificationError as error:
        print(f"verify.py: {error}", file=sys.stderr)
    except OSError as error:
        print(f"verify.py: required command or file failed: {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main())

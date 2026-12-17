#!/usr/bin/env python3
"""Read-only release and snapshot verification gate.

The release workflow calls this script before retaining a build bundle, before
uploading draft assets, after uploading, and after publishing. A local operator
can verify an unsigned snapshot with the same archive gate. It never writes
to GitHub, never obtains secrets, and fails closed on ambiguous input.
"""

from __future__ import annotations

import sys
from typing import assert_never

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
from release_gpg import verify_signing_key
from verification_arguments import (
    BundleArguments,
    CohortArguments,
    DraftArguments,
    FamilyArguments,
    LocalArguments,
    RemoteArguments,
    SigningArguments,
    SnapshotArguments,
    TypeScriptBundleArguments,
    parse_arguments,
)
from verification_support import VerificationError


def run_local(args: LocalArguments) -> None:
    match args:
        case SigningArguments(gpg):
            verify_signing_key(gpg)
        case SnapshotArguments("snapshot", bundle):
            verify_snapshot(bundle)
        case SnapshotArguments("typescript-snapshot", bundle):
            verify_typescript_snapshot(bundle)


def run_family(args: FamilyArguments) -> None:
    if isinstance(args, CohortArguments):
        verify_source_cohort(args.tag, args.root)
        return
    if isinstance(args, TypeScriptBundleArguments):
        verify_typescript_bundle(args.bundle, args.tag, args.gpg, args.sha)
        return
    if args.typescript_family is None:
        verify_bundle(args.bundle, args.tag, args.gpg)
        return
    verify_release(args.bundle, args.typescript_family, args.tag, args.sha, args.gpg)


def remote_digests(args: RemoteArguments) -> dict[str, str]:
    if args.typescript_family is None:
        return verify_bundle(args.bundle, args.tag, args.gpg)
    return verify_release(args.bundle, args.typescript_family, args.tag, args.sha, args.gpg)


def run_remote(args: DraftArguments | RemoteArguments) -> None:
    identity = ReleaseIdentity(args.tag, args.sha, args.release_id)
    captures = release_capture(args.captures)
    if isinstance(args, DraftArguments):
        if args.select_only:
            print(select_draft_release(captures, args.tag, args.sha))
            return
        release_id = verify_release_state(captures, identity, phase=DRAFT_PHASE, digests=None)
        print(release_id)
        return
    phase = UPLOADED_PHASE if args.command == "uploaded" else PUBLISHED_PHASE
    verify_release_state(captures, identity, phase=phase, digests=remote_digests(args))


def main(argv: list[str] | None = None) -> int:
    args = parse_arguments(argv, __doc__)
    try:
        if isinstance(args, (SigningArguments, SnapshotArguments)):
            run_local(args)
            return 0
        validate_tag_sha(args.tag, args.sha)
        match args:
            case RemoteArguments() | DraftArguments():
                run_remote(args)
            case CohortArguments() | BundleArguments() | TypeScriptBundleArguments():
                run_family(args)
            case _:
                assert_never(args)
        return 0
    except VerificationError as error:
        print(f"verify.py: {error}", file=sys.stderr)
    except OSError as error:
        print(f"verify.py: required command or file failed: {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main())

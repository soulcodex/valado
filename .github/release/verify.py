#!/usr/bin/env python3
"""Read-only release and snapshot verification gate.

The release workflow calls this script before retaining a build bundle, before
uploading draft assets, after uploading, and after publishing. A local operator
can verify an unsigned snapshot with the same archive gate. It never writes
to GitHub, never obtains secrets, and fails closed on ambiguous input.
"""

from __future__ import annotations

import argparse
import os
import sys
from pathlib import Path

from release_bundle import verify_bundle, verify_snapshot
from release_contract import validate_repo, validate_tag_sha
from release_github import (
    DRAFT_PHASE,
    PUBLISHED_PHASE,
    UPLOADED_PHASE,
    ReleaseIdentity,
    verify_release_state,
)
from release_gpg import verify_signing_key
from verification_support import VerificationError

DEFAULT_PUBLIC_KEY = Path("release/public.asc")
GITHUB_REPOSITORY_ENV = "GITHUB_REPOSITORY"
RELEASE_ID_ERROR = "release ID must be a positive integer"


def positive_release_id(value: str) -> int:
    try:
        parsed = int(value)
    except ValueError as error:
        raise argparse.ArgumentTypeError(RELEASE_ID_ERROR) from error
    if parsed <= 0:
        raise argparse.ArgumentTypeError(RELEASE_ID_ERROR)
    return parsed


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    subparsers = parser.add_subparsers(dest="command", required=True)

    signing = subparsers.add_parser("signing-key", help="verify the isolated signing key")
    signing.add_argument("--public-key", type=Path, default=DEFAULT_PUBLIC_KEY)

    bundle = subparsers.add_parser("bundle", help="verify the retained local bundle")
    bundle.add_argument("--bundle", type=Path, required=True)
    bundle.add_argument("--tag", required=True)
    bundle.add_argument("--sha", required=True)
    bundle.add_argument("--public-key", type=Path, default=DEFAULT_PUBLIC_KEY)

    snapshot = subparsers.add_parser("snapshot", help="verify an unsigned local snapshot directory")
    snapshot.add_argument("--bundle", type=Path, required=True)

    draft = subparsers.add_parser("draft", help="verify the empty draft release and print its ID")
    draft.add_argument("--tag", required=True)
    draft.add_argument("--sha", required=True)
    draft.add_argument("--release-id", type=positive_release_id)
    draft.add_argument("--repo", default=os.environ.get(GITHUB_REPOSITORY_ENV, ""))

    uploaded = subparsers.add_parser("uploaded", help="verify uploaded draft assets")
    uploaded.add_argument("--bundle", type=Path, required=True)
    uploaded.add_argument("--tag", required=True)
    uploaded.add_argument("--sha", required=True)
    uploaded.add_argument("--release-id", type=positive_release_id, required=True)
    uploaded.add_argument("--repo", default=os.environ.get(GITHUB_REPOSITORY_ENV, ""))
    uploaded.add_argument("--public-key", type=Path, default=DEFAULT_PUBLIC_KEY)

    published = subparsers.add_parser("published", help="verify the published release")
    published.add_argument("--bundle", type=Path, required=True)
    published.add_argument("--tag", required=True)
    published.add_argument("--sha", required=True)
    published.add_argument("--release-id", type=positive_release_id, required=True)
    published.add_argument("--repo", default=os.environ.get(GITHUB_REPOSITORY_ENV, ""))
    published.add_argument("--public-key", type=Path, default=DEFAULT_PUBLIC_KEY)

    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    try:
        if args.command == "signing-key":
            verify_signing_key(args.public_key)
            return 0
        if args.command == "snapshot":
            verify_snapshot(args.bundle)
            return 0
        validate_tag_sha(args.tag, args.sha)
        if args.command == "bundle":
            verify_bundle(args.bundle, args.tag, args.public_key)
            return 0
        repo = validate_repo(args.repo)
        if args.command == "draft":
            release_id = verify_release_state(
                repo,
                ReleaseIdentity(args.tag, args.sha, args.release_id),
                phase=DRAFT_PHASE,
                digests=None,
            )
            print(release_id)
            return 0
        digests = verify_bundle(args.bundle, args.tag, args.public_key)
        phase = UPLOADED_PHASE if args.command == "uploaded" else PUBLISHED_PHASE
        verify_release_state(
            repo,
            ReleaseIdentity(args.tag, args.sha, args.release_id),
            phase=phase,
            digests=digests,
        )
        return 0
    except VerificationError as error:
        print(f"verify.py: {error}", file=sys.stderr)
        return 1
    except OSError as error:
        print(f"verify.py: required command or file failed: {error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())

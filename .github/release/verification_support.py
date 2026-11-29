"""Shared failure, command, and digest primitives for release verification."""

from __future__ import annotations

import hashlib
import os
import subprocess
from pathlib import Path
from typing import NoReturn

COMMAND_ERROR_DETAIL_LIMIT = 2000


class VerificationError(Exception):
    pass


def fail(message: str) -> NoReturn:
    raise VerificationError(message)


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as source:
        for chunk in iter(lambda: source.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def run_command(
    args: list[str], *, label: str, check: bool = True
) -> subprocess.CompletedProcess[str]:
    environment = dict(os.environ)
    environment["GH_PROMPT_DISABLED"] = "1"
    environment["NO_COLOR"] = "1"
    process = subprocess.run(  # noqa: S603 - fixed gh/gpg executables; structured argv, no shell
        args,
        check=False,
        capture_output=True,
        text=True,
        env=environment,
    )
    if check and process.returncode != 0:
        detail = process.stderr.strip() or process.stdout.strip() or "no output"
        fail(
            f"{label} failed with status {process.returncode}: "
            f"{detail[-COMMAND_ERROR_DETAIL_LIMIT:]}"
        )
    return process

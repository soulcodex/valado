#!/usr/bin/env python3
"""Reject explicit Markdown files above the shared physical line cap."""

from __future__ import annotations

import argparse
import json
import re
import shutil
import subprocess
import sys
from typing import Sequence, cast

PINNED_VERSION = "rumdl 0.3.5"
RULE_ID = "valado/max-file-lines"
MAX_LINES = 350
EXPORT_PROTOCOL = "rumdl.elements"
PROTOCOL_VERSION = 1
SOURCE_HASH = re.compile(r"^[0-9a-f]{64}$")
CLEAN = 0
FINDINGS = 1
FAILURE = 2


class CheckArguments:
    files: list[str]


class CheckError(Exception):
    """A tool, input, or protocol failure."""


def run(
    executable: str, arguments: list[str], payload: bytes | None = None
) -> subprocess.CompletedProcess[bytes]:
    try:
        return subprocess.run(  # noqa: S603 - pinned rumdl, structured argv, no shell
            [executable, *arguments], input=payload, capture_output=True, check=False
        )
    except OSError as error:
        raise CheckError(f"cannot run rumdl: {error}") from error


def failure_text(result: subprocess.CompletedProcess[bytes]) -> str:
    return result.stderr.decode("utf-8", errors="replace").strip() or "no diagnostic output"


def verify_tool() -> str:
    executable = shutil.which("rumdl")
    if executable is None:
        raise CheckError(f"{PINNED_VERSION} is not available")
    result = run(executable, ["--version"])
    version = result.stdout.decode("utf-8", errors="replace").strip()
    if result.returncode != CLEAN:
        raise CheckError(f"{PINNED_VERSION} version probe failed")
    if version != PINNED_VERSION:
        raise CheckError(f"expected {PINNED_VERSION}, found {version or 'no version output'}")
    return executable


def export_document(executable: str, path: str) -> tuple[str, str]:
    result = run(executable, ["experimental", "export-elements", path])
    if result.returncode != CLEAN:
        raise CheckError(f"{path}: {failure_text(result)}")
    try:
        document = json.loads(result.stdout)
    except (UnicodeDecodeError, json.JSONDecodeError) as error:
        raise CheckError(f"{path}: malformed export") from error
    if not isinstance(document, dict):
        raise CheckError(f"{path}: malformed export")
    payload = cast(dict[str, object], document)
    protocol_ok = (
        payload.get("protocol") == EXPORT_PROTOCOL
        and payload.get("protocol_version") == PROTOCOL_VERSION
    )
    source = payload.get("source")
    source_hash = payload.get("source_hash")
    if (
        not protocol_ok
        or not isinstance(source, str)
        or not isinstance(source_hash, str)
        or SOURCE_HASH.fullmatch(source_hash) is None
    ):
        raise CheckError(f"{path}: malformed export payload")
    return source, source_hash


def physical_lines(source: str) -> int:
    return source.count("\n") + (1 if source and not source.endswith("\n") else 0)


def first_excess_offset(source: str) -> int | None:
    if physical_lines(source) <= MAX_LINES:
        return None
    data = source.encode("utf-8")
    offset = 0
    for _ in range(MAX_LINES):
        offset = data.index(b"\n", offset) + 1
    return offset


def diagnostic_payload(source: str, source_hash: str) -> bytes:
    diagnostics: list[dict[str, object]] = []
    offset = first_excess_offset(source)
    if offset is not None:
        count = physical_lines(source)
        diagnostics.append(
            {
                "rule": RULE_ID,
                "start_byte": offset,
                "end_byte": offset,
                "message": f"File has {count} physical lines. Maximum is {MAX_LINES}.",
            }
        )
    response = {
        "protocol": "rumdl.diagnostics",
        "protocol_version": PROTOCOL_VERSION,
        "source_hash": source_hash,
        "diagnostics": diagnostics,
    }
    return json.dumps(response).encode("utf-8")


def check_file(executable: str, path: str) -> tuple[int, bytes]:
    source, source_hash = export_document(executable, path)
    try:
        payload = diagnostic_payload(source, source_hash)
    except UnicodeEncodeError as error:
        raise CheckError(f"{path}: exported source is not valid UTF-8") from error
    result = run(executable, ["experimental", "report-diagnostics", path], payload)
    if result.returncode == CLEAN:
        return CLEAN, b""
    if result.returncode == FINDINGS:
        return FINDINGS, result.stdout
    raise CheckError(f"{path}: {failure_text(result)}")


def check_files(executable: str, paths: Sequence[str]) -> int:
    status = CLEAN
    for path in paths:
        try:
            file_status, output = check_file(executable, path)
        except CheckError as error:
            print(f"markdown-check: {error}", file=sys.stderr)
            status = FAILURE
            continue
        if output:
            sys.stdout.buffer.write(output)
        status = max(status, file_status)
    return status


def main(argv: Sequence[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("files", nargs="+", help="explicit Markdown files to check")
    arguments = parser.parse_args(argv, namespace=CheckArguments())
    try:
        executable = verify_tool()
    except CheckError as error:
        print(f"markdown-check: {error}", file=sys.stderr)
        return FAILURE
    return check_files(executable, arguments.files)


if __name__ == "__main__":
    sys.exit(main())

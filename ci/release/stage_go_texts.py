#!/usr/bin/env python3
"""Stage the selected Go license and patent texts from captured module metadata."""

from __future__ import annotations

import argparse
import sys
import tempfile
from pathlib import Path

from release_notices import GO_TEXT_NAMES
from verification_support import VerificationError, fail, load_json_object

EXPECTED_TOOLCHAIN = "go1.27.4"
EXPECTED_MODULE = "golang.org/x/mod"


class StageArguments:
    go_env: Path
    go_module: Path
    destination: Path


def require_regular_file(path: Path, label: str) -> None:
    if path.is_symlink() or not path.is_file():
        fail(f"{label} is missing, not a regular file, or a symlink: {path}")


def read_text(source: Path, name: str) -> bytes:
    require_regular_file(source, f"Go {name}")
    content = source.read_bytes()
    if not content:
        fail(f"Go {name} is empty: {source}")
    return content


def write_text(destination: Path, name: str, content: bytes) -> None:
    with tempfile.NamedTemporaryFile(dir=destination, prefix=f".{name}.", delete=False) as handle:
        temporary = Path(handle.name)
        handle.write(content)
    try:
        if temporary.read_bytes() != content:
            fail(f"staged Go {name} does not match the selected source text")
        temporary.replace(destination / name)
    finally:
        temporary.unlink(missing_ok=True)


def parse_args(arguments: list[str]) -> StageArguments:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--go-env", required=True, type=Path)
    parser.add_argument("--go-module", required=True, type=Path)
    parser.add_argument("--destination", required=True, type=Path)
    return parser.parse_args(arguments, namespace=StageArguments())


def run(args: StageArguments) -> None:
    environment = load_json_object(args.go_env, "captured go env")
    if environment.get("GOVERSION") != EXPECTED_TOOLCHAIN:
        fail(f"captured Go toolchain must be {EXPECTED_TOOLCHAIN}")
    module = load_json_object(args.go_module, "captured Go module metadata")
    if module.get("Path") != EXPECTED_MODULE:
        fail(f"captured module must be {EXPECTED_MODULE}")
    directory = module.get("Dir")
    if not isinstance(directory, str):
        fail("captured module directory is missing")
    module_directory = Path(directory)
    if not module_directory.is_absolute() or not module_directory.is_dir():
        fail("captured module directory is not an absolute directory")
    contents = {name: read_text(module_directory / name, name) for name in GO_TEXT_NAMES}
    args.destination.mkdir(parents=True, exist_ok=True)
    for name in GO_TEXT_NAMES:
        write_text(args.destination, name, contents[name])


def main(arguments: list[str]) -> int:
    try:
        run(parse_args(arguments))
        return 0
    except VerificationError as error:
        print(f"stage_go_texts.py: {error}", file=sys.stderr)
    except OSError as error:
        print(f"stage_go_texts.py: required file failed: {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

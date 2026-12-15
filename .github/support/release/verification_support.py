"""Shared failure, JSON, and digest primitives for release verification."""

from __future__ import annotations

import hashlib
import json
from pathlib import Path
from typing import NoReturn, cast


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


def _object_without_duplicate_keys(pairs: list[tuple[str, object]]) -> dict[str, object]:
    result: dict[str, object] = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate key {key!r}")
        result[key] = value
    return result


def parse_json_value(data: bytes, description: str) -> object:
    try:
        return json.loads(data, object_pairs_hook=_object_without_duplicate_keys)
    except (UnicodeDecodeError, ValueError) as error:
        fail(f"{description} is not valid JSON: {error}")


def load_json_value(path: Path, description: str) -> object:
    try:
        data = path.read_bytes()
    except OSError as error:
        fail(f"{description} is unavailable: {error}")
    return parse_json_value(data, description)


def parse_json_object(data: bytes, description: str) -> dict[str, object]:
    value = parse_json_value(data, description)
    if not isinstance(value, dict):
        fail(f"{description} must be a JSON object")
    return cast(dict[str, object], value)


def load_json_object(path: Path, description: str) -> dict[str, object]:
    try:
        data = path.read_bytes()
    except OSError as error:
        fail(f"{description} is unavailable: {error}")
    return parse_json_object(data, description)


def require_exact_keys(value: dict[str, object], keys: frozenset[str], description: str) -> None:
    actual = set(value)
    if actual != set(keys):
        missing = sorted(keys - actual)
        extra = sorted(actual - keys)
        fail(f"{description} has unexpected keys: missing={missing} extra={extra}")

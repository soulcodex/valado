"""Static repository and installer payloads for policy guard behavior tests."""

from __future__ import annotations

CLI_VERSION = "v0.1.0"

GO_MOD = "module example.com/guard\n\ngo 1.27.4\n"
MANIFEST = """apiVersion: valado.soulcodex.link/v1alpha1
components:
  a: { paths: ["internal/a/**"] }
  b: { paths: ["internal/b/**"] }
  c: { paths: ["internal/c/**"] }
rules:
  - id: a-deps
    from: a
    allow: { components: [b], kinds: [project] }
  - id: b-leaf
    from: b
    allow: { kinds: [project] }
  - id: c-leaf
    from: c
    allow: { kinds: [project] }
limits: { max_findings: 10 }
"""
ALLOWED_A = """package a

import "example.com/guard/internal/b"

func A() string { return b.B() }
"""
UPDATED_ALLOWED_A = """package a

import "example.com/guard/internal/b"

func A() string { return b.B() + "!" }
"""
FORBIDDEN_A = """package a

import (
	"example.com/guard/internal/b"
	_ "example.com/guard/internal/c"
)

func A() string { return b.B() }
"""
B_SOURCE = 'package b\n\nfunc B() string { return "b" }\n'
C_SOURCE = 'package c\n\nfunc C() string { return "c" }\n'

PASSTHROUGH_INSTALLER = """#!/bin/sh
set -eu

printf 'attempted\\n' >> "$VALADO_TEST_INSTALLER_MARKER"

version=
bin_dir=
adapter=go
strict=0
while [ "$#" -gt 0 ]; do
  case "$1" in
    --version) version=$2; shift 2 ;;
    --bin-dir) bin_dir=$2; shift 2 ;;
    --adapter) adapter=$2; shift 2 ;;
    --strict-signature) strict=1; shift ;;
    *) echo "unexpected argument" >&2; exit 64 ;;
  esac
done

[ "$strict" -eq 1 ]
[ "$version" = "v0.1.0" ]
if [ "$adapter" = "typescript" ]; then
  [ -n "${XDG_DATA_HOME:-}" ] || exit 65
fi
mkdir -p "$bin_dir"
cp "$VALADO_TEST_INSTALL_SOURCE" "$bin_dir/valado"
chmod 0755 "$bin_dir/valado"
"""

FAILING_INSTALLER = """#!/bin/sh
set -eu

printf 'attempted\\n' >> "$VALADO_TEST_INSTALLER_MARKER"
echo "simulated acquisition failure" >&2
exit 1
"""

EMPTY_INSTALLER = """#!/bin/sh
set -eu

printf 'attempted\\n' >> "$VALADO_TEST_INSTALLER_MARKER"
exit 0
"""

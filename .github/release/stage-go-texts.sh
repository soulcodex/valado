#!/bin/sh
set -eu

EXPECTED_TOOLCHAIN=go1.27.4
LICENSE_SHA256=911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad
PATENTS_SHA256=96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc
MODULE=golang.org/x/mod

die() {
  printf 'stage-go-texts.sh: %s\n' "$*" >&2
  exit 1
}

sha256() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d ' ' -f 1
  else
    shasum -a 256 "$1" | cut -d ' ' -f 1
  fi
}

[ "$#" -eq 1 ] || die "usage: $0 <destination-directory>"
destination=$1

command -v go >/dev/null 2>&1 || die "go command not found on PATH"

toolchain=$(go env GOVERSION)
[ "$toolchain" = "$EXPECTED_TOOLCHAIN" ] || die "Go toolchain $EXPECTED_TOOLCHAIN required, found $toolchain"

if ! module_dir=$(go list -m -f '{{.Dir}}' "$MODULE"); then
  die "cannot resolve $MODULE; run go mod download first"
fi
[ -n "$module_dir" ] && [ -d "$module_dir" ] || die "$MODULE source directory is missing: $module_dir"

mkdir -p "$destination"

stage_file() {
  source=$1
  name=$2
  expected=$3
  [ -f "$source" ] || die "missing $name at $source"
  actual=$(sha256 "$source")
  [ "$actual" = "$expected" ] || die "$name digest $actual does not match $expected"
  temporary="$destination/.$name.tmp.$$"
  cp "$source" "$temporary"
  staged=$(sha256 "$temporary")
  [ "$staged" = "$expected" ] || die "staged $name digest $staged does not match $expected"
  mv "$temporary" "$destination/$name"
}

stage_file "$module_dir/LICENSE" LICENSE "$LICENSE_SHA256"
stage_file "$module_dir/PATENTS" PATENTS "$PATENTS_SHA256"

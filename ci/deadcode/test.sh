#!/bin/sh
set -eu

ROOT=$(CDPATH='' cd -- "$(dirname -- "$0")/../.." && pwd)
GATE="$ROOT/ci/deadcode/check.sh"
FIXTURES="$ROOT/ci/deadcode/testdata"

if [ "$#" -ne 1 ]; then
  printf 'Usage: ci/deadcode/test.sh <path-to-prepared-deadcode>\n' >&2
  exit 2
fi

case "$1" in
  /*) DEADCODE=$1 ;;
  *) DEADCODE="$(pwd)/$1" ;;
esac

if [ ! -f "$DEADCODE" ] || [ ! -x "$DEADCODE" ]; then
  printf 'error: deadcode binary is missing or not executable: %s\n' "$1" >&2
  exit 2
fi

WORK=$(mktemp -d "${TMPDIR:-/tmp}/valado-deadcode-fixtures.XXXXXX") || {
  printf 'error: could not create a fixture workspace\n' >&2
  exit 2
}

cleanup() {
  rm -rf "$WORK"
}
trap cleanup 0
trap 'cleanup; exit 2' 1 2 15

case_name=""
prepare_fixture() {
  fixture_name=$1
  fixture_dir="$WORK/$fixture_name"
  mkdir -p "$fixture_dir"
  cp -R "$FIXTURES/$fixture_name/." "$fixture_dir/"
  if [ "$fixture_name" = "invalid" ]; then
    mv "$fixture_dir/internal/broken/broken.go.invalid" "$fixture_dir/internal/broken/broken.go"
  fi
}

run_gate_case() {
  gate_dir=$1
  gate_binary=$2
  set +e
  (cd "$gate_dir" && "$GATE" "$gate_binary") >"$WORK/out" 2>"$WORK/err"
  gate_status=$?
  set -e
}

fail() {
  printf 'FAIL %s: %s\n' "$case_name" "$1" >&2
  if [ -f "$WORK/out" ]; then
    cat "$WORK/out" >&2
  fi
  if [ -f "$WORK/err" ]; then
    cat "$WORK/err" >&2
  fi
  exit 1
}

expect_status() {
  if [ "$gate_status" -ne "$1" ]; then
    fail "gate exited $gate_status, want $1"
  fi
}

expect_empty() {
  if [ -s "$1" ]; then
    fail "$2 is not empty"
  fi
}

expect_contains() {
  if ! grep -Fq "$1" "$2"; then
    fail "missing '$1' in $3"
  fi
}

expect_not_contains() {
  if grep -Fq "$1" "$2"; then
    fail "unexpected '$1' in $3"
  fi
}

case_name="reachable interface fixture"
prepare_fixture clean
run_gate_case "$fixture_dir" "$DEADCODE"
expect_status 0
expect_empty "$WORK/out" "stdout"
expect_empty "$WORK/err" "stderr"
printf 'PASS %s\n' "$case_name"

case_name="orphan exported constructor fixture"
prepare_fixture orphan
run_gate_case "$fixture_dir" "$DEADCODE"
expect_status 1
expect_empty "$WORK/err" "stderr"
expect_contains "internal/orphan/orphan.go" "$WORK/out" "stdout"
expect_contains "NewThing" "$WORK/out" "stdout"
for target in darwin_amd64 darwin_arm64 linux_amd64 linux_arm64; do
  expect_contains "[$target]" "$WORK/out" "stdout"
done
printf 'PASS %s\n' "$case_name"

case_name="test-only constructor fixture"
prepare_fixture test-only
run_gate_case "$fixture_dir" "$DEADCODE"
expect_status 1
expect_empty "$WORK/err" "stderr"
expect_contains "internal/orphan/orphan.go" "$WORK/out" "stdout"
expect_contains "NewThing" "$WORK/out" "stdout"
printf 'PASS %s\n' "$case_name"

case_name="darwin-only dead function fixture"
prepare_fixture darwin-only
run_gate_case "$fixture_dir" "$DEADCODE"
expect_status 1
expect_empty "$WORK/err" "stderr"
expect_contains "internal/platform/dead_darwin.go" "$WORK/out" "stdout"
expect_contains "DeadOnDarwin" "$WORK/out" "stdout"
expect_contains "[darwin_amd64]" "$WORK/out" "stdout"
expect_contains "[darwin_arm64]" "$WORK/out" "stdout"
expect_not_contains "[linux_amd64]" "$WORK/out" "stdout"
expect_not_contains "[linux_arm64]" "$WORK/out" "stdout"
printf 'PASS %s\n' "$case_name"

case_name="invalid Go source fixture"
prepare_fixture invalid
run_gate_case "$fixture_dir" "$DEADCODE"
expect_status 2
if [ ! -s "$WORK/err" ]; then
  fail "stderr is empty for analyzer failure"
fi
printf 'PASS %s\n' "$case_name"

case_name="missing analyzer path"
mkdir -p "$WORK/missing-run"
run_gate_case "$WORK/missing-run" "$WORK/no-such/v0.54.0/deadcode"
expect_status 2
if [ ! -s "$WORK/err" ]; then
  fail "stderr is empty for missing analyzer"
fi
printf 'PASS %s\n' "$case_name"

case_name="missing owned off-mode context"
prepare_fixture clean
mkdir -p "$WORK/no-context/v0.54.0"
ln -s "$DEADCODE" "$WORK/no-context/v0.54.0/deadcode"
run_gate_case "$fixture_dir" "$WORK/no-context/v0.54.0/deadcode"
expect_status 2
if [ -e "$WORK/no-context/context" ]; then
  fail "gate created missing owned context state"
fi
if [ ! -s "$WORK/err" ]; then
  fail "stderr is empty for missing context"
fi
printf 'PASS %s\n' "$case_name"

printf 'All deadcode gate fixtures passed.\n'

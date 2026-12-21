#!/bin/sh
set -eu

SCRIPT_DIR=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
ROOT=$(CDPATH='' cd -- "$SCRIPT_DIR/.." && pwd)
DEADCODE_BIN="$ROOT/.venv-quality/bin/deadcode"
DEADCODE_FILTER='^github\.com/soulcodex/valado($|/)'
TMP_DIR=""

cleanup() {
  if [ -n "$TMP_DIR" ] && [ -d "$TMP_DIR" ]; then
    rm -rf "$TMP_DIR"
  fi
}

trap cleanup 0
trap 'cleanup; exit 1' 1 2 15

die() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

cd "$ROOT"
export GOTOOLCHAIN=local

if [ ! -f "$DEADCODE_BIN" ] || [ ! -x "$DEADCODE_BIN" ]; then
  die "deadcode is missing at .venv-quality/bin/deadcode. Run scripts/setup.sh --install"
fi

TMP_DIR=$(mktemp -d "${TMPDIR:-/tmp}/valado-go-check.XXXXXX") || die "could not create a temporary directory"

gofmt -l cmd internal schemas test examples > "$TMP_DIR/gofmt.txt"
if [ -s "$TMP_DIR/gofmt.txt" ]; then
  cat "$TMP_DIR/gofmt.txt" >&2
  exit 1
fi

go build -o "$TMP_DIR/valado" ./cmd/valado
go vet -tags integration ./... ./internal/adapters/analysis/typescript/testdata/collector
golangci-lint config verify
golangci-lint run --build-tags integration ./... ./internal/adapters/analysis/typescript/testdata/collector

deadcode_findings=0
for target in darwin_amd64 darwin_arm64 linux_amd64 linux_arm64; do
  goos=${target%_*}
  goarch=${target#*_}
  output="$TMP_DIR/deadcode-$target.txt"
  errors="$TMP_DIR/deadcode-$target.err"
  status=0
  GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 "$DEADCODE_BIN" \
    -filter="$DEADCODE_FILTER" ./cmd/... ./internal/... ./schemas \
    >"$output" 2>"$errors" || status=$?
  if [ -s "$errors" ]; then
    cat "$errors" >&2
  fi
  if [ "$status" -ne 0 ]; then
    printf 'deadcode failed for %s with exit status %s\n' "$target" "$status" >&2
    exit "$status"
  fi
  if [ -s "$output" ]; then
    printf 'deadcode findings for %s:\n' "$target" >&2
    cat "$output" >&2
    deadcode_findings=1
  fi
done
if [ "$deadcode_findings" -ne 0 ]; then
  exit 1
fi

go test ./...
go test -race ./...

smoke_status=0
"$TMP_DIR/valado" check examples/go || smoke_status=$?
if [ "$smoke_status" -ne 1 ]; then
  printf 'expected the intentional example violation with exit status 1, got %s\n' "$smoke_status" >&2
  exit 1
fi
"$TMP_DIR/valado" check examples/go --config valado-relaxed.yaml
"$TMP_DIR/valado" policy diff examples/go examples/go \
  --base-config valado.yaml \
  --candidate-config valado-relaxed.yaml > "$TMP_DIR/policy-diff.txt"
grep -q '^equivalent: false$' "$TMP_DIR/policy-diff.txt"

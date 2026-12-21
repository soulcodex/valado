#!/bin/sh
set -eu

DEADCODE_COMMAND_PATH="golang.org/x/tools/cmd/deadcode"
DEADCODE_MODULE_PATH="golang.org/x/tools"
DEADCODE_VERSION="v0.54.0"
DEADCODE_FILTER='^github\.com/soulcodex/valado($|/)'

fail() {
  printf 'error: %s\n' "$*" >&2
  exit 2
}

if [ "$#" -ne 1 ]; then
  printf 'Usage: ci/deadcode/check.sh <path-to-prepared-deadcode>\n' >&2
  exit 2
fi

case "$1" in
  */*) ;;
  *)
    printf 'Usage: ci/deadcode/check.sh <path-to-prepared-deadcode>\n' >&2
    fail "deadcode path must include its managed state directory"
    ;;
esac

if [ ! -f "$1" ] || [ ! -x "$1" ]; then
  fail "deadcode binary is missing or not executable: $1"
fi

deadcode_bin_dir=$(CDPATH='' cd -- "$(dirname -- "$1")" && pwd) || fail "cannot resolve deadcode path: $1"
deadcode_bin="$deadcode_bin_dir/$(basename -- "$1")"
state_root=$(CDPATH='' cd -- "$deadcode_bin_dir/.." && pwd) || fail "cannot resolve owned deadcode state directory"
home_dir="$state_root/context/home"
config_dir="$state_root/context/config"
gocache_dir="$state_root/cache/build"
gomodcache_dir="$state_root/cache/mod"
gopath_dir="$state_root/cache/path"

for state_dir in "$home_dir" "$config_dir" "$gocache_dir" "$gomodcache_dir" "$gopath_dir"; do
  if [ ! -d "$state_dir" ]; then
    fail "prepared owned deadcode Go state is missing: $state_dir. Run scripts/setup.sh --install or prepare the CI context"
  fi
done

case "$(uname -s)" in
  Darwin) telemetry_mode_file="$home_dir/Library/Application Support/go/telemetry/mode" ;;
  Linux) telemetry_mode_file="$config_dir/go/telemetry/mode" ;;
  *) fail "unsupported host $(uname -s) for the prepared Go telemetry context" ;;
esac

if [ ! -f "$telemetry_mode_file" ] || [ "$(awk 'NR == 1 { print $1; exit }' "$telemetry_mode_file" 2>/dev/null)" != "off" ]; then
  fail "owned Go telemetry-off context is not prepared at $state_root/context"
fi

reports_dir=$(mktemp -d "$state_root/reports.XXXXXX") || fail "cannot create an owned report directory under $state_root"
mkdir -p "$reports_dir/tmp"

trap 'rm -rf "$reports_dir"' 0
trap 'rm -rf "$reports_dir"; exit 2' 1 2 15

run_scoped() {
  env -u GOENV -u GOTELEMETRY -u GOFLAGS -u GOWORK -u GOOS -u GOARCH -u CGO_ENABLED \
    -u GOPROXY -u GOSUMDB -u GOPRIVATE -u GONOSUMDB -u GOINSECURE -u GONOSUMCHECK \
    HOME="$home_dir" \
    XDG_CONFIG_HOME="$config_dir" \
    GOPATH="$gopath_dir" \
    GOMODCACHE="$gomodcache_dir" \
    GOCACHE="$gocache_dir" \
    TMPDIR="$reports_dir/tmp" \
    GOTOOLCHAIN=local \
    GOWORK=off \
    "$@"
}

metadata_file="$reports_dir/metadata.txt"
metadata_err="$reports_dir/metadata.stderr"
if ! run_scoped go version -m "$deadcode_bin" >"$metadata_file" 2>"$metadata_err"; then
  if [ -s "$metadata_err" ]; then
    cat "$metadata_err" >&2
  fi
  fail "could not read deadcode Go metadata from $deadcode_bin"
fi
if [ -s "$metadata_err" ]; then
  cat "$metadata_err" >&2
fi
if ! awk \
  -v command_path="$DEADCODE_COMMAND_PATH" \
  -v module_path="$DEADCODE_MODULE_PATH" \
  -v module_version="$DEADCODE_VERSION" '
    $1 == "path" && $2 == command_path { command_ok = 1 }
    $1 == "mod" && $2 == module_path && $3 == module_version { module_ok = 1 }
    END { exit !(command_ok && module_ok) }
  ' "$metadata_file"; then
  cat "$metadata_file" >&2
  fail "deadcode metadata does not match $DEADCODE_COMMAND_PATH from $DEADCODE_MODULE_PATH $DEADCODE_VERSION"
fi

findings=0
failed=0
for target in darwin_amd64 darwin_arm64 linux_amd64 linux_arm64; do
  goos=${target%_*}
  goarch=${target#*_}
  out="$reports_dir/$target.stdout"
  err="$reports_dir/$target.stderr"
  status=0
  run_scoped env \
    GOFLAGS=-mod=readonly \
    GOOS="$goos" \
    GOARCH="$goarch" \
    CGO_ENABLED=0 \
    GOPROXY=off \
    "$deadcode_bin" -test=false -tags= -generated=true \
    "-filter=$DEADCODE_FILTER" ./cmd/... ./internal/... ./schemas \
    >"$out" 2>"$err" || status=$?
  if [ "$status" -ne 0 ]; then
    printf 'error: deadcode %s failed with exit status %s\n' "$target" "$status" >&2
    if [ -s "$err" ]; then
      cat "$err" >&2
    fi
    failed=1
    continue
  fi
  if [ -s "$err" ]; then
    cat "$err" >&2
  fi
  if [ -s "$out" ]; then
    printf '[%s]\n' "$target"
    cat "$out"
    findings=1
  fi
done

if [ "$failed" -ne 0 ]; then
  exit 2
fi
if [ "$findings" -ne 0 ]; then
  exit 1
fi
exit 0

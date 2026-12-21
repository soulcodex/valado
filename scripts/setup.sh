#!/bin/sh
set -eu

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

GO_VERSION="1.27.4"
GOLANGCI_LINT_VERSION="2.15.0"
DEADCODE_VERSION="0.54.0"
DEADCODE_COMMAND_PATH="golang.org/x/tools/cmd/deadcode"
DEADCODE_MODULE_PATH="golang.org/x/tools"
RUMDL_VERSION="0.3.5"
SHELLCHECK_VERSION="0.11.0"
SHELLCHECK_DARWIN_ARM64_SHA256="56affdd8de5527894dca6dc3d7e0a99a873b0f004d7aabc30ae407d3f48b0a79"
SHELLCHECK_DARWIN_X86_64_SHA256="3c89db4edcab7cf1c27bff178882e0f6f27f7afdf54e859fa041fca10febe4c6"
SHELLCHECK_LINUX_ARM64_SHA256="12b331c1d2db6b9eb13cfca64306b1b157a86eb69db83023e261eaa7e7c14588"
SHELLCHECK_LINUX_X86_64_SHA256="8c3be12b05d5c177a04c29e3c78ce89ac86f1595681cab149b65b97c4e227198"
PYTHON_VERSION="3.12"
RUFF_VERSION="0.17.7"
PYMAXLINES_VERSION="0.7.0"
PYLINT_VERSION="4.2.0"
PYREFLY_VERSION="1.5.3"
PYREFLY_DARWIN_ARM64_SHA256="2b56872d1041d012c9cb996559035c2a33a7a08b9667e8ac456c552b385b490f"
PYREFLY_DARWIN_X86_64_SHA256="7063d85e94203a1469f00fbcd2b2f8a6843eefffc11245e3a529a9a84017b00a"
PYREFLY_LINUX_ARM64_SHA256="935e4189a97ae137746fe92c4e60099a4cc3dd3c09aa4a6bb4e1ac3a48c64d2b"
PYREFLY_LINUX_X86_64_SHA256="249cd42414923d4bf3df7db7f2f1d6bb7b2fd4d101389a1bf50844b10bd21f4f"
UV_VERSION="0.13.9"

# These pins must match the shared CI workflows under .github/workflows/, and
# tool behavior is configured by ci/pyproject.toml.
SCRIPT_DIR=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
ROOT=$(CDPATH='' cd -- "$SCRIPT_DIR/.." && pwd)
SUPPORT_DIR="$ROOT/ci"
LOCK_FILE="$SUPPORT_DIR/uv.lock"
# The .venv* name keeps pymaxlines discovery out, and .gitignore covers Ruff.
STATE="$ROOT/.venv-quality"
VENV_DIR="$STATE/python"
PYREFLY_DIR="$STATE/pyrefly/$PYREFLY_VERSION"
PYREFLY_BIN="$PYREFLY_DIR/pyrefly"
LOCAL_SHELLCHECK="$STATE/shellcheck/$SHELLCHECK_VERSION/shellcheck"
SHELLCHECK_TMP=""
PYREFLY_TMP=""
DEADCODE_ROOT="$STATE/deadcode"
DEADCODE_VERSION_DIR="$DEADCODE_ROOT/v$DEADCODE_VERSION"
DEADCODE_BIN="$DEADCODE_VERSION_DIR/deadcode"
DEADCODE_PREFLIGHT_TMP=""
DEADCODE_INSTALL_TMP=""
DEADCODE_NEW_ROOT="no"
DEADCODE_VERSION_DIR_CREATED="no"
DEADCODE_PUBLISHED="no"
DEADCODE_INSTALL_COMPLETE="no"
DEADCODE_CONTEXT_CREATED="no"
DEADCODE_CACHE_CREATED="no"
GO_STATE_ROOT="$DEADCODE_ROOT"
GO_CONTEXT_HOME=""
GO_CONTEXT_CONFIG=""
GO_CONTEXT_GOCACHE=""
GO_CONTEXT_GOMODCACHE=""
GO_CONTEXT_GOPATH=""
GO_CONTEXT_TMP=""
GO_CONTEXT_READY="no"

MODE="check"
MODE_SET="no"
FAILURES=0

# ---------------------------------------------------------------------------
# Usage and diagnostics
# ---------------------------------------------------------------------------

usage() {
  cat <<'EOF'
Usage: scripts/setup.sh [--check | --install]

  --check    Verify required local quality tools without network access or
             installation (default).
  --install  Provision the checkout-local ShellCheck (when the system copy
             is missing or incompatible), Pyrefly native checker, the
             uv-locked Python quality environment, and pinned deadcode
             analyzer. Other external tools must already be installed.
             Go metadata and deadcode analysis use an owned telemetry-off
             HOME/config context and checkout-local caches.

Supported hosts: macOS and Linux. See docs/dev/LOCAL_QUALITY_SETUP.md.
EOF
}

die() {
  printf 'error: %s\n' "$*" >&2
  exit 1
}

ok() {
  printf '  ok    %s\n' "$*"
}

fail() {
  printf '  FAIL  %s\n' "$*" >&2
  FAILURES=$((FAILURES + 1))
}

show_path() {
  case "$1" in
    "$ROOT"/*) printf '%s' "${1#"$ROOT"/}" ;;
    *) printf '%s' "$1" ;;
  esac
}

# ---------------------------------------------------------------------------
# Shared tool utilities
# ---------------------------------------------------------------------------

run_uv() {
  UV_CACHE_DIR="$STATE/uv-cache" \
    UV_PYTHON_INSTALL_DIR="$STATE/uv-python" \
    uv --no-config "$@"
}

run_uv_project() {
  UV_CACHE_DIR="$STATE/uv-cache" \
    UV_PYTHON_INSTALL_DIR="$STATE/uv-python" \
    UV_PROJECT_ENVIRONMENT="$VENV_DIR" \
    uv --no-config "$@"
}

read_pymaxlines_version() {
  # The pinned pymaxlines version discards --version output when stdout is a pipe.
  pymaxlines_tmp=$(mktemp "${TMPDIR:-/tmp}/valado-pymaxlines.XXXXXX") || return 1
  if ! "$1" --version >"$pymaxlines_tmp" 2>/dev/null; then
    rm -f "$pymaxlines_tmp"
    return 1
  fi
  pymaxlines_output=$(cat "$pymaxlines_tmp")
  rm -f "$pymaxlines_tmp"
  printf '%s' "$pymaxlines_output"
}

shellcheck_version_of() {
  "$1" --version 2>/dev/null | awk '$1 == "version:" { print $2; exit }'
}

file_sha256() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{ print $1 }'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{ print $1 }'
  else
    return 1
  fi
}

# ---------------------------------------------------------------------------
# ShellCheck provisioning
# ---------------------------------------------------------------------------

cleanup_shellcheck_tmp() {
  if [ -n "$SHELLCHECK_TMP" ] && [ -d "$SHELLCHECK_TMP" ]; then
    rm -rf "$SHELLCHECK_TMP"
  fi
}

cleanup_pyrefly_tmp() {
  if [ -n "$PYREFLY_TMP" ] && [ -d "$PYREFLY_TMP" ]; then
    rm -rf "$PYREFLY_TMP"
  fi
}

remove_deadcode_tree() {
  deadcode_remove_target=$1
  if [ -d "$deadcode_remove_target" ] && [ ! -L "$deadcode_remove_target" ]; then
    chmod -R u+w "$deadcode_remove_target" 2>/dev/null || true
  fi
  rm -rf "$deadcode_remove_target"
}

cleanup_deadcode_preflight_tmp() {
  if [ -n "$DEADCODE_PREFLIGHT_TMP" ] && [ -d "$DEADCODE_PREFLIGHT_TMP" ]; then
    remove_deadcode_tree "$DEADCODE_PREFLIGHT_TMP"
  fi
}

cleanup_deadcode_install_state() {
  if [ -n "$DEADCODE_INSTALL_TMP" ] && [ -d "$DEADCODE_INSTALL_TMP" ]; then
    remove_deadcode_tree "$DEADCODE_INSTALL_TMP"
  fi
  if [ "$DEADCODE_INSTALL_COMPLETE" != "yes" ]; then
    if [ "$DEADCODE_VERSION_DIR_CREATED" = "yes" ] && [ "$DEADCODE_PUBLISHED" != "yes" ]; then
      remove_deadcode_tree "$DEADCODE_VERSION_DIR"
    fi
    if [ "$DEADCODE_NEW_ROOT" = "yes" ]; then
      remove_deadcode_tree "$DEADCODE_ROOT"
    else
      if [ "$DEADCODE_CONTEXT_CREATED" = "yes" ]; then
        remove_deadcode_tree "$DEADCODE_ROOT/context"
      fi
      if [ "$DEADCODE_CACHE_CREATED" = "yes" ]; then
        remove_deadcode_tree "$DEADCODE_ROOT/cache"
      fi
    fi
  fi
}

trap 'cleanup_shellcheck_tmp; cleanup_pyrefly_tmp; cleanup_deadcode_preflight_tmp; cleanup_deadcode_install_state' 0
trap 'cleanup_shellcheck_tmp; cleanup_pyrefly_tmp; cleanup_deadcode_preflight_tmp; cleanup_deadcode_install_state; exit 1' 1 2 15

local_shellcheck_ok() {
  [ -x "$LOCAL_SHELLCHECK" ] || return 1
  local_shellcheck_version=$(shellcheck_version_of "$LOCAL_SHELLCHECK") || return 1
  [ "$local_shellcheck_version" = "$SHELLCHECK_VERSION" ]
}

system_shellcheck_ok() {
  command -v shellcheck >/dev/null 2>&1 || return 1
  system_shellcheck_version=$(shellcheck_version_of "$(command -v shellcheck)") || return 1
  [ "$system_shellcheck_version" = "$SHELLCHECK_VERSION" ]
}

provision_shellcheck() {
  if ! command -v curl >/dev/null 2>&1; then
    die "curl is required to provision ShellCheck $SHELLCHECK_VERSION. Install curl and retry"
  fi
  if ! command -v tar >/dev/null 2>&1; then
    die "tar is required to extract ShellCheck $SHELLCHECK_VERSION. Install tar and retry"
  fi
  if ! command -v sha256sum >/dev/null 2>&1 && ! command -v shasum >/dev/null 2>&1; then
    die "sha256sum or shasum is required to verify the ShellCheck archive. Install a SHA-256 utility and retry"
  fi

  case "$(uname -s)" in
    Darwin)
      shellcheck_archive_os=darwin
      case "$(uname -m)" in
        arm64)
          shellcheck_archive_arch=aarch64
          shellcheck_expected_sha=$SHELLCHECK_DARWIN_ARM64_SHA256
          ;;
        x86_64)
          shellcheck_archive_arch=x86_64
          shellcheck_expected_sha=$SHELLCHECK_DARWIN_X86_64_SHA256
          ;;
        *)
          die "no official ShellCheck $SHELLCHECK_VERSION archive for macOS/$(uname -m). Install it separately"
          ;;
      esac
      ;;
    Linux)
      shellcheck_archive_os=linux
      case "$(uname -m)" in
        aarch64 | arm64)
          shellcheck_archive_arch=aarch64
          shellcheck_expected_sha=$SHELLCHECK_LINUX_ARM64_SHA256
          ;;
        x86_64 | amd64)
          shellcheck_archive_arch=x86_64
          shellcheck_expected_sha=$SHELLCHECK_LINUX_X86_64_SHA256
          ;;
        *)
          die "no official ShellCheck $SHELLCHECK_VERSION archive for Linux/$(uname -m). Install it separately"
          ;;
      esac
      ;;
    *)
      die "no official ShellCheck $SHELLCHECK_VERSION archive for $(uname -s)/$(uname -m). Install it separately"
      ;;
  esac

  shellcheck_archive="shellcheck-v$SHELLCHECK_VERSION.$shellcheck_archive_os.$shellcheck_archive_arch.tar.xz"
  shellcheck_url="https://github.com/koalaman/shellcheck/releases/download/v$SHELLCHECK_VERSION/$shellcheck_archive"
  SHELLCHECK_TMP=$(mktemp -d "${TMPDIR:-/tmp}/valado-shellcheck.XXXXXX") || die "could not create a private temporary directory for ShellCheck"
  shellcheck_download="$SHELLCHECK_TMP/$shellcheck_archive"
  shellcheck_binary="$SHELLCHECK_TMP/shellcheck"

  printf 'Downloading ShellCheck %s from %s...\n' "$SHELLCHECK_VERSION" "$shellcheck_url"
  if ! curl --fail --silent --show-error --location \
    --proto '=https' --proto-redir '=https' \
    --output "$shellcheck_download" "$shellcheck_url"; then
    die "could not download ShellCheck $SHELLCHECK_VERSION. Check network access and retry"
  fi

  shellcheck_downloaded_sha=$(file_sha256 "$shellcheck_download") || die "could not compute the SHA-256 digest of the ShellCheck archive"
  if [ "$shellcheck_downloaded_sha" != "$shellcheck_expected_sha" ]; then
    die "ShellCheck archive checksum mismatch: expected $shellcheck_expected_sha, got ${shellcheck_downloaded_sha:-none}. Nothing was installed"
  fi

  if ! tar -xJOf "$shellcheck_download" "shellcheck-v$SHELLCHECK_VERSION/shellcheck" >"$shellcheck_binary"; then
    die "could not extract shellcheck-v$SHELLCHECK_VERSION/shellcheck. Verify tar supports xz archives"
  fi
  if [ ! -s "$shellcheck_binary" ]; then
    die "extracted ShellCheck binary is empty. Nothing was installed"
  fi
  chmod 755 "$shellcheck_binary"
  shellcheck_binary_version=$(shellcheck_version_of "$shellcheck_binary") || shellcheck_binary_version=""
  if [ "$shellcheck_binary_version" != "$SHELLCHECK_VERSION" ]; then
    die "downloaded ShellCheck reports '${shellcheck_binary_version:-unknown}', but expected $SHELLCHECK_VERSION. Nothing was installed"
  fi

  if [ -e "$LOCAL_SHELLCHECK" ]; then
    die "refusing to overwrite existing $(show_path "$LOCAL_SHELLCHECK"). Remove it and rerun --install"
  fi
  mkdir -p "$STATE/shellcheck/$SHELLCHECK_VERSION"
  mv "$shellcheck_binary" "$LOCAL_SHELLCHECK"
  chmod 755 "$LOCAL_SHELLCHECK"
  rm -rf "$SHELLCHECK_TMP"
  SHELLCHECK_TMP=""
  printf 'Installed ShellCheck %s at %s\n' "$SHELLCHECK_VERSION" "$(show_path "$LOCAL_SHELLCHECK")"
}

prepare_shellcheck_state() {
  if [ -e "$LOCAL_SHELLCHECK" ]; then
    if local_shellcheck_ok; then
      printf 'ShellCheck state already prepared at %s\n' "$(show_path "$LOCAL_SHELLCHECK")"
      return 0
    fi
    printf 'error: existing project-local ShellCheck at %s is not version %s.\n' \
      "$(show_path "$LOCAL_SHELLCHECK")" "$SHELLCHECK_VERSION" >&2
    printf 'Remove only that version directory, then rerun --install: rm -rf %s\n' \
      "$(show_path "$STATE/shellcheck/$SHELLCHECK_VERSION")" >&2
    exit 1
  fi
  if system_shellcheck_ok; then
    printf 'Reusing system ShellCheck %s from %s\n' "$SHELLCHECK_VERSION" "$(command -v shellcheck)"
    return 0
  fi
  provision_shellcheck
}

# ---------------------------------------------------------------------------
# Pyrefly provisioning
# ---------------------------------------------------------------------------

pyrefly_version_of() {
  "$1" --version 2>/dev/null
}

local_pyrefly_ok() {
  [ -x "$PYREFLY_BIN" ] || return 1
  local_pyrefly_version=$(pyrefly_version_of "$PYREFLY_BIN") || return 1
  [ "$local_pyrefly_version" = "pyrefly $PYREFLY_VERSION" ]
}

provision_pyrefly() {
  if ! command -v curl >/dev/null 2>&1; then
    die "curl is required to provision Pyrefly $PYREFLY_VERSION. Install curl and retry"
  fi
  if ! command -v tar >/dev/null 2>&1; then
    die "tar is required to extract Pyrefly $PYREFLY_VERSION. Install tar and retry"
  fi
  if ! command -v sha256sum >/dev/null 2>&1 && ! command -v shasum >/dev/null 2>&1; then
    die "sha256sum or shasum is required to verify the Pyrefly archive. Install a SHA-256 utility and retry"
  fi

  case "$(uname -s)" in
    Darwin)
      case "$(uname -m)" in
        arm64)
          pyrefly_archive=pyrefly-macos-arm64.tar.gz
          pyrefly_expected_sha=$PYREFLY_DARWIN_ARM64_SHA256
          ;;
        x86_64)
          pyrefly_archive=pyrefly-macos-x86_64.tar.gz
          pyrefly_expected_sha=$PYREFLY_DARWIN_X86_64_SHA256
          ;;
        *)
          die "no official Pyrefly $PYREFLY_VERSION archive for macOS/$(uname -m). Install it separately"
          ;;
      esac
      ;;
    Linux)
      case "$(uname -m)" in
        aarch64 | arm64)
          pyrefly_archive=pyrefly-linux-arm64.tar.gz
          pyrefly_expected_sha=$PYREFLY_LINUX_ARM64_SHA256
          ;;
        x86_64 | amd64)
          pyrefly_archive=pyrefly-linux-x86_64.tar.gz
          pyrefly_expected_sha=$PYREFLY_LINUX_X86_64_SHA256
          ;;
        *)
          die "no official Pyrefly $PYREFLY_VERSION archive for Linux/$(uname -m). Install it separately"
          ;;
      esac
      ;;
    *)
      die "no official Pyrefly $PYREFLY_VERSION archive for $(uname -s)/$(uname -m). Install it separately"
      ;;
  esac

  pyrefly_url="https://github.com/pyrefly-org/pyrefly/releases/download/$PYREFLY_VERSION/$pyrefly_archive"
  PYREFLY_TMP=$(mktemp -d "${TMPDIR:-/tmp}/valado-pyrefly.XXXXXX") || die "could not create a private temporary directory for Pyrefly"
  pyrefly_download="$PYREFLY_TMP/$pyrefly_archive"
  pyrefly_binary="$PYREFLY_TMP/pyrefly"

  printf 'Downloading Pyrefly %s from %s...\n' "$PYREFLY_VERSION" "$pyrefly_url"
  if ! curl --fail --silent --show-error --location \
    --proto '=https' --proto-redir '=https' \
    --output "$pyrefly_download" "$pyrefly_url"; then
    die "could not download Pyrefly $PYREFLY_VERSION. Check network access and retry"
  fi

  pyrefly_downloaded_sha=$(file_sha256 "$pyrefly_download") || die "could not compute the SHA-256 digest of the Pyrefly archive"
  if [ "$pyrefly_downloaded_sha" != "$pyrefly_expected_sha" ]; then
    die "Pyrefly archive checksum mismatch: expected $pyrefly_expected_sha, got ${pyrefly_downloaded_sha:-none}. Nothing was installed"
  fi

  if ! tar -xOzf "$pyrefly_download" pyrefly >"$pyrefly_binary"; then
    die "could not extract pyrefly from the Pyrefly archive. Verify tar supports gzip archives"
  fi
  if [ ! -s "$pyrefly_binary" ]; then
    die "extracted Pyrefly binary is empty. Nothing was installed"
  fi
  chmod 755 "$pyrefly_binary"
  pyrefly_binary_version=$(pyrefly_version_of "$pyrefly_binary") || pyrefly_binary_version=""
  if [ "$pyrefly_binary_version" != "pyrefly $PYREFLY_VERSION" ]; then
    die "downloaded Pyrefly reports '${pyrefly_binary_version:-unknown}', but expected 'pyrefly $PYREFLY_VERSION'. Nothing was installed"
  fi

  if [ -e "$PYREFLY_BIN" ]; then
    die "refusing to overwrite existing $(show_path "$PYREFLY_BIN"). Remove it and rerun --install"
  fi
  mkdir -p "$PYREFLY_DIR"
  mv "$pyrefly_binary" "$PYREFLY_BIN"
  chmod 755 "$PYREFLY_BIN"
  rm -rf "$PYREFLY_TMP"
  PYREFLY_TMP=""
  printf 'Installed Pyrefly %s at %s\n' "$PYREFLY_VERSION" "$(show_path "$PYREFLY_BIN")"
}

prepare_pyrefly_state() {
  if [ -e "$PYREFLY_DIR" ]; then
    if local_pyrefly_ok; then
      printf 'Pyrefly state already prepared at %s\n' "$(show_path "$PYREFLY_BIN")"
      return 0
    fi
    printf 'error: existing project-local Pyrefly at %s is not version %s.\n' \
      "$(show_path "$PYREFLY_BIN")" "$PYREFLY_VERSION" >&2
    printf 'Remove only that version directory, then rerun --install: rm -rf %s\n' \
      "$(show_path "$PYREFLY_DIR")" >&2
    exit 1
  fi
  provision_pyrefly
}

# ---------------------------------------------------------------------------
# Owned Go context and deadcode provisioning
# ---------------------------------------------------------------------------

use_go_state_root() {
  GO_STATE_ROOT=$1
  GO_CONTEXT_HOME="$GO_STATE_ROOT/context/home"
  GO_CONTEXT_CONFIG="$GO_STATE_ROOT/context/config"
  GO_CONTEXT_GOCACHE="$GO_STATE_ROOT/cache/build"
  GO_CONTEXT_GOMODCACHE="$GO_STATE_ROOT/cache/mod"
  GO_CONTEXT_GOPATH="$GO_STATE_ROOT/cache/path"
  GO_CONTEXT_TMP="$GO_STATE_ROOT/cache/tmp"
}

go_context_env() {
  env -u GOENV -u GOTELEMETRY -u GOFLAGS -u GOOS -u GOARCH -u CGO_ENABLED \
    HOME="$GO_CONTEXT_HOME" \
    XDG_CONFIG_HOME="$GO_CONTEXT_CONFIG" \
    GOPATH="$GO_CONTEXT_GOPATH" \
    GOMODCACHE="$GO_CONTEXT_GOMODCACHE" \
    GOCACHE="$GO_CONTEXT_GOCACHE" \
    TMPDIR="$GO_CONTEXT_TMP" \
    GOTOOLCHAIN=local \
    GOWORK=off \
    "$@"
}

go_telemetry_mode_file() {
  case "$(uname -s)" in
    Darwin) printf '%s/Library/Application Support/go/telemetry/mode' "$GO_CONTEXT_HOME" ;;
    Linux) printf '%s/go/telemetry/mode' "$GO_CONTEXT_CONFIG" ;;
  esac
}

go_context_prepared() {
  [ -d "$GO_CONTEXT_HOME" ] || return 1
  [ -d "$GO_CONTEXT_CONFIG" ] || return 1
  [ -d "$GO_CONTEXT_GOCACHE" ] || return 1
  [ -d "$GO_CONTEXT_GOMODCACHE" ] || return 1
  [ -d "$GO_CONTEXT_GOPATH" ] || return 1
  [ -d "$GO_CONTEXT_TMP" ] || return 1
  go_mode_file=$(go_telemetry_mode_file)
  [ -f "$go_mode_file" ] || return 1
  go_mode=$(awk 'NR == 1 { print $1; exit }' "$go_mode_file" 2>/dev/null) || return 1
  [ "$go_mode" = "off" ]
}

prepare_go_context() {
  if go_context_prepared; then
    return 0
  fi
  if ! command -v go >/dev/null 2>&1; then
    die "Go: not found on PATH. Install go$GO_VERSION separately"
  fi
  mkdir -p "$GO_CONTEXT_HOME" "$GO_CONTEXT_CONFIG" "$GO_CONTEXT_GOCACHE" \
    "$GO_CONTEXT_GOMODCACHE" "$GO_CONTEXT_GOPATH" "$GO_CONTEXT_TMP"
  if ! go_context_env go telemetry off >/dev/null 2>&1; then
    die "could not prepare the owned Go telemetry-off context at $(show_path "$GO_STATE_ROOT/context"). Ensure go$GO_VERSION is installed and retry"
  fi
  if ! go_context_prepared; then
    die "owned Go telemetry-off context at $(show_path "$GO_STATE_ROOT/context") was not prepared correctly"
  fi
}

prepare_installation_preflight_context() {
  DEADCODE_PREFLIGHT_TMP=$(mktemp -d "${TMPDIR:-/tmp}/valado-deadcode-preflight.XXXXXX") || die "could not create a private temporary directory for Go preflight"
  use_go_state_root "$DEADCODE_PREFLIGHT_TMP"
  if command -v go >/dev/null 2>&1; then
    prepare_go_context
  fi
}

deadcode_binary_matches() {
  deadcode_candidate=$1
  [ -f "$deadcode_candidate" ] && [ -x "$deadcode_candidate" ] || return 1
  deadcode_metadata=$(go_context_env go version -m "$deadcode_candidate" 2>/dev/null) || return 1
  printf '%s\n' "$deadcode_metadata" | awk \
    -v command_path="$DEADCODE_COMMAND_PATH" \
    -v module_path="$DEADCODE_MODULE_PATH" \
    -v module_version="v$DEADCODE_VERSION" '
      $1 == "path" && $2 == command_path { command_ok = 1 }
      $1 == "mod" && $2 == module_path && $3 == module_version { module_ok = 1 }
      END { exit !(command_ok && module_ok) }
    '
}

provision_deadcode() {
  DEADCODE_INSTALL_TMP=$(mktemp -d "${TMPDIR:-/tmp}/valado-deadcode.XXXXXX") || die "could not create a private temporary directory for deadcode"
  mkdir -p "$DEADCODE_INSTALL_TMP/bin"
  if ! go_context_env env GOBIN="$DEADCODE_INSTALL_TMP/bin" \
    go install "$DEADCODE_COMMAND_PATH@v$DEADCODE_VERSION"; then
    die "could not install deadcode v$DEADCODE_VERSION. Check network access and retry"
  fi
  staged_deadcode="$DEADCODE_INSTALL_TMP/bin/deadcode"
  if ! deadcode_binary_matches "$staged_deadcode"; then
    die "installed deadcode metadata does not match $DEADCODE_COMMAND_PATH from $DEADCODE_MODULE_PATH v$DEADCODE_VERSION. Nothing was published"
  fi
  if [ -e "$DEADCODE_VERSION_DIR" ] || [ -L "$DEADCODE_VERSION_DIR" ]; then
    die "refusing to overwrite existing $(show_path "$DEADCODE_VERSION_DIR"). Preserve it and remove only that version directory before retrying"
  fi
  mkdir -p "$DEADCODE_ROOT"
  mkdir "$DEADCODE_VERSION_DIR"
  DEADCODE_VERSION_DIR_CREATED="yes"
  if ! mv "$staged_deadcode" "$DEADCODE_BIN"; then
    die "could not publish deadcode v$DEADCODE_VERSION at $(show_path "$DEADCODE_BIN")"
  fi
  DEADCODE_PUBLISHED="yes"
  rm -rf "$DEADCODE_INSTALL_TMP"
  DEADCODE_INSTALL_TMP=""
  printf 'Installed deadcode %s at %s\n' "$DEADCODE_VERSION" "$(show_path "$DEADCODE_BIN")"
}

prepare_deadcode_modules() {
  if ! (cd "$ROOT" && go_context_env env GOFLAGS=-mod=readonly go mod download); then
    die "could not prepare Go modules in the owned deadcode cache. Check network access and go.sum integrity, then retry --install"
  fi
}

prepare_deadcode_state() {
  if [ ! -e "$DEADCODE_ROOT" ] && [ ! -L "$DEADCODE_ROOT" ]; then
    DEADCODE_NEW_ROOT="yes"
  fi
  if [ ! -e "$DEADCODE_ROOT/context" ] && [ ! -L "$DEADCODE_ROOT/context" ]; then
    DEADCODE_CONTEXT_CREATED="yes"
  fi
  if [ ! -e "$DEADCODE_ROOT/cache" ] && [ ! -L "$DEADCODE_ROOT/cache" ]; then
    DEADCODE_CACHE_CREATED="yes"
  fi
  prepare_go_context
  if [ -e "$DEADCODE_VERSION_DIR" ] || [ -L "$DEADCODE_VERSION_DIR" ]; then
    if ! deadcode_binary_matches "$DEADCODE_BIN"; then
      printf 'error: existing project-local deadcode at %s does not match %s from %s v%s.\n' \
        "$(show_path "$DEADCODE_BIN")" "$DEADCODE_COMMAND_PATH" "$DEADCODE_MODULE_PATH" "$DEADCODE_VERSION" >&2
      printf 'Preserve it as needed, then remove only that version directory and rerun --install: rm -rf %s\n' \
        "$(show_path "$DEADCODE_VERSION_DIR")" >&2
      exit 1
    fi
    printf 'Deadcode state already prepared at %s\n' "$(show_path "$DEADCODE_BIN")"
  else
    provision_deadcode
  fi
  prepare_deadcode_modules
  DEADCODE_INSTALL_COMPLETE="yes"
}

# ---------------------------------------------------------------------------
# External tool checks
# ---------------------------------------------------------------------------

check_go() {
  if ! command -v go >/dev/null 2>&1; then
    GO_CONTEXT_READY="no"
    fail "Go: not found on PATH. Install go$GO_VERSION separately"
    return
  fi
  if ! go_context_prepared; then
    GO_CONTEXT_READY="no"
    fail "Go: owned telemetry-off context is missing at $(show_path "$GO_STATE_ROOT/context"). Run scripts/setup.sh --install (no Go command was run)"
    return
  fi
  GO_CONTEXT_READY="yes"
  go_actual=$(go_context_env go version 2>/dev/null | awk '{ print $3 }') || go_actual=""
  if [ "$go_actual" = "go$GO_VERSION" ]; then
    ok "Go go$GO_VERSION"
  else
    fail "Go: found '${go_actual:-unknown}'. Require go$GO_VERSION (this script never changes GOTOOLCHAIN or installs Go)"
  fi
}

check_golangci_lint() {
  if ! command -v golangci-lint >/dev/null 2>&1; then
    fail "golangci-lint: not found on PATH. Install $GOLANGCI_LINT_VERSION separately"
    return
  fi
  lint_actual=$(golangci-lint version --short 2>/dev/null) || lint_actual=""
  if [ "$lint_actual" = "$GOLANGCI_LINT_VERSION" ]; then
    ok "golangci-lint $GOLANGCI_LINT_VERSION"
  else
    fail "golangci-lint: found '${lint_actual:-unknown}'. Require $GOLANGCI_LINT_VERSION"
  fi
}

check_rumdl() {
  if ! command -v rumdl >/dev/null 2>&1; then
    fail "rumdl: not found on PATH. Install $RUMDL_VERSION separately"
    return
  fi
  rumdl_actual=$(rumdl --version 2>/dev/null) || rumdl_actual=""
  if [ "$rumdl_actual" = "rumdl $RUMDL_VERSION" ]; then
    ok "rumdl $RUMDL_VERSION"
  else
    fail "rumdl: found '${rumdl_actual:-unknown}'. Require 'rumdl $RUMDL_VERSION'"
  fi
}

check_gpg() {
  if ! command -v gpg >/dev/null 2>&1; then
    fail "GPG: not found on PATH. Install GnuPG (required by release-verifier tests). No credentials are read"
    return
  fi
  gpg_actual=$(gpg --version 2>/dev/null | awk 'NR == 1 { print; exit }') || gpg_actual=""
  ok "GPG ${gpg_actual:-present}"
}

check_shellcheck() {
  if [ -e "$LOCAL_SHELLCHECK" ]; then
    if [ ! -x "$LOCAL_SHELLCHECK" ]; then
      fail "ShellCheck: project-local path $(show_path "$LOCAL_SHELLCHECK") is not executable. Remove $(show_path "$STATE/shellcheck/$SHELLCHECK_VERSION") and rerun --install"
      return
    fi
    shellcheck_actual=$(shellcheck_version_of "$LOCAL_SHELLCHECK") || shellcheck_actual=""
    if [ "$shellcheck_actual" = "$SHELLCHECK_VERSION" ]; then
      ok "ShellCheck $SHELLCHECK_VERSION (project-local)"
    else
      fail "ShellCheck: project-local binary reports '${shellcheck_actual:-unknown}'. Require $SHELLCHECK_VERSION (remove $(show_path "$STATE/shellcheck/$SHELLCHECK_VERSION") and rerun --install)"
    fi
    return
  fi
  if ! command -v shellcheck >/dev/null 2>&1; then
    fail "ShellCheck: not found on PATH or at $(show_path "$LOCAL_SHELLCHECK"). Rerun --install to provision $SHELLCHECK_VERSION"
    return
  fi
  shellcheck_actual=$(shellcheck_version_of "$(command -v shellcheck)") || shellcheck_actual=""
  if [ "$shellcheck_actual" = "$SHELLCHECK_VERSION" ]; then
    ok "ShellCheck $SHELLCHECK_VERSION"
  else
    fail "ShellCheck: found '${shellcheck_actual:-unknown}'. Require $SHELLCHECK_VERSION (rerun --install to provision the pinned binary)"
  fi
}

check_uv() {
  if ! command -v uv >/dev/null 2>&1; then
    fail "uv: not found on PATH. Install uv $UV_VERSION separately (required by scripts/setup.sh --install)"
    return
  fi
  uv_actual=$(uv --version 2>/dev/null | awk '{ print $2 }') || uv_actual=""
  if [ "$uv_actual" = "$UV_VERSION" ]; then
    ok "uv $UV_VERSION"
  else
    fail "uv: found '${uv_actual:-unknown}'. Require $UV_VERSION (this script never upgrades or downgrades uv)"
  fi
}

check_external_tools() {
  external_include_shellcheck=$1
  printf '\nExternal tools\n'
  check_go
  check_golangci_lint
  check_rumdl
  if [ "$external_include_shellcheck" = "yes" ]; then
    check_shellcheck
  fi
  check_gpg
  check_uv
}

# ---------------------------------------------------------------------------
# Project-local tool checks
# ---------------------------------------------------------------------------

check_venv_tool() {
  tool_name=$1
  tool_path=$2
  tool_expected=$3
  if [ ! -x "$tool_path" ]; then
    fail "$tool_name: not installed in $(show_path "$VENV_DIR"). Run scripts/setup.sh --install"
    return
  fi
  if [ "$tool_name" = "pymaxlines" ]; then
    tool_actual=$(read_pymaxlines_version "$tool_path") || tool_actual=""
  elif [ "$tool_name" = "Pylint" ]; then
    tool_actual=$("$tool_path" --version 2>/dev/null | awk 'NR == 1 { print; exit }') || tool_actual=""
  else
    tool_actual=$("$tool_path" --version 2>/dev/null) || tool_actual=""
  fi
  if [ "$tool_actual" = "$tool_expected" ]; then
    ok "$tool_name $tool_expected"
  else
    fail "$tool_name: found '${tool_actual:-unknown}'. Require '$tool_expected' (remove $(show_path "$VENV_DIR") and rerun --install)"
  fi
}

check_python_lock() {
  if [ ! -f "$LOCK_FILE" ]; then
    fail "Python lock: missing $(show_path "$LOCK_FILE"). Restore the locked ci quality environment"
    return 1
  fi
}

check_python_environment() {
  if ! check_python_lock; then
    return
  fi
  if [ ! -e "$VENV_DIR" ]; then
    fail "Python $PYTHON_VERSION environment: missing at $(show_path "$VENV_DIR"). Run scripts/setup.sh --install"
    return
  fi
  if [ ! -x "$VENV_DIR/bin/python" ]; then
    fail "Python $PYTHON_VERSION environment: $(show_path "$VENV_DIR") is not a usable virtual environment. Remove it and rerun --install"
    return
  fi
  python_actual=$("$VENV_DIR/bin/python" -c 'import sys; print(f"{sys.version_info.major}.{sys.version_info.minor}")' 2>/dev/null) || python_actual=""
  if [ "$python_actual" = "$PYTHON_VERSION" ]; then
    ok "Python $PYTHON_VERSION environment"
  else
    fail "Python environment: found '${python_actual:-unknown}'. Require $PYTHON_VERSION (remove $(show_path "$VENV_DIR") and rerun --install)"
  fi
  if run_uv_project --offline --project "$SUPPORT_DIR" sync --locked --check >/dev/null 2>&1; then
    ok "locked Python quality environment"
  else
    fail "Python environment: not synchronized with $(show_path "$LOCK_FILE") or its offline cache. Rerun --install after checking the lock and cache"
  fi
  check_venv_tool "Ruff" "$VENV_DIR/bin/ruff" "ruff $RUFF_VERSION"
  check_venv_tool "pymaxlines" "$VENV_DIR/bin/pymaxlines" "pymaxlines $PYMAXLINES_VERSION"
  check_venv_tool "Pylint" "$VENV_DIR/bin/pylint" "pylint $PYLINT_VERSION"
}

check_pyrefly() {
  if [ ! -x "$PYREFLY_BIN" ]; then
    fail "Pyrefly $PYREFLY_VERSION: missing at $(show_path "$PYREFLY_BIN"). Run scripts/setup.sh --install"
    return
  fi
  pyrefly_actual=$(pyrefly_version_of "$PYREFLY_BIN") || pyrefly_actual=""
  if [ "$pyrefly_actual" = "pyrefly $PYREFLY_VERSION" ]; then
    ok "Pyrefly $PYREFLY_VERSION"
  else
    fail "Pyrefly: found '${pyrefly_actual:-unknown}'. Require 'pyrefly $PYREFLY_VERSION' (remove $(show_path "$PYREFLY_DIR") and rerun --install)"
  fi
}

check_deadcode() {
  if [ ! -x "$DEADCODE_BIN" ]; then
    if [ -e "$DEADCODE_VERSION_DIR" ] || [ -L "$DEADCODE_VERSION_DIR" ]; then
      fail "Deadcode: invalid project-local state at $(show_path "$DEADCODE_VERSION_DIR"). Remove that directory and rerun --install"
    else
      fail "Deadcode $DEADCODE_VERSION: missing at $(show_path "$DEADCODE_BIN"). Run scripts/setup.sh --install"
    fi
    return
  fi
  if [ "$GO_CONTEXT_READY" != "yes" ]; then
    return
  fi
  if deadcode_binary_matches "$DEADCODE_BIN"; then
    ok "Deadcode $DEADCODE_VERSION (project-local)"
  else
    fail "Deadcode: $(show_path "$DEADCODE_BIN") does not match $DEADCODE_COMMAND_PATH from $DEADCODE_MODULE_PATH v$DEADCODE_VERSION. Remove $(show_path "$DEADCODE_VERSION_DIR") and rerun --install"
  fi
}

run_checks() {
  FAILURES=0
  GO_CONTEXT_READY="no"
  printf 'Checking required local quality tools (offline, read-only).\n'
  check_external_tools yes
  printf '\nProject-local tools\n'
  check_python_environment
  check_pyrefly
  check_deadcode
  if [ "$FAILURES" -eq 0 ]; then
    printf '\nAll required local quality tools are ready.\n'
    return 0
  fi
  printf '\n%d required check(s) failed.\n' "$FAILURES" >&2
  printf 'Provision project-local ShellCheck, Pyrefly, Python tools, and deadcode with scripts/setup.sh --install. Install other missing external tools separately.\n' >&2
  printf 'Commands and recovery are documented in docs/dev/LOCAL_QUALITY_SETUP.md.\n' >&2
  return 1
}

# ---------------------------------------------------------------------------
# Provisioning
# ---------------------------------------------------------------------------

preflight_external_tools() {
  FAILURES=0
  GO_CONTEXT_READY="no"
  check_external_tools no
  [ "$FAILURES" -eq 0 ]
}

python_state_ok() {
  [ -f "$LOCK_FILE" ] || return 1
  [ -x "$VENV_DIR/bin/python" ] || return 1
  python_state_version=$("$VENV_DIR/bin/python" -c 'import sys; print(f"{sys.version_info.major}.{sys.version_info.minor}")' 2>/dev/null) || return 1
  [ "$python_state_version" = "$PYTHON_VERSION" ] || return 1
  ruff_state_version=$("$VENV_DIR/bin/ruff" --version 2>/dev/null) || return 1
  [ "$ruff_state_version" = "ruff $RUFF_VERSION" ] || return 1
  pymaxlines_state_version=$(read_pymaxlines_version "$VENV_DIR/bin/pymaxlines") || return 1
  [ "$pymaxlines_state_version" = "pymaxlines $PYMAXLINES_VERSION" ] || return 1
  pylint_state_version=$("$VENV_DIR/bin/pylint" --version 2>/dev/null | awk 'NR == 1 { print; exit }') || return 1
  [ "$pylint_state_version" = "pylint $PYLINT_VERSION" ] || return 1
  run_uv_project --offline --project "$SUPPORT_DIR" sync --locked --check >/dev/null 2>&1
}

prepare_python_state() {
  if [ ! -f "$LOCK_FILE" ]; then
    die "missing $(show_path "$LOCK_FILE"). Restore the locked Python quality environment before running --install"
  fi
  if [ -e "$VENV_DIR" ]; then
    if python_state_ok; then
      printf 'Python state already prepared at %s\n' "$(show_path "$VENV_DIR")"
      return 0
    fi
    printf 'error: existing Python environment at %s is not a compatible Python %s, Ruff %s, pymaxlines %s and Pylint %s environment for the locked quality dependencies.\n' \
      "$(show_path "$VENV_DIR")" "$PYTHON_VERSION" "$RUFF_VERSION" "$PYMAXLINES_VERSION" "$PYLINT_VERSION" >&2
    printf 'Preserve it as needed, then remove only that directory and rerun --install: rm -rf %s\n' \
      "$(show_path "$VENV_DIR")" >&2
    exit 1
  fi
  mkdir -p "$STATE"
  if command -v "python$PYTHON_VERSION" >/dev/null 2>&1; then
    python_command=$(command -v "python$PYTHON_VERSION")
    python_host_version=$("$python_command" -c 'import sys; print(f"{sys.version_info.major}.{sys.version_info.minor}")' 2>/dev/null) || python_host_version=""
    if [ "$python_host_version" != "$PYTHON_VERSION" ]; then
      die "python$PYTHON_VERSION reports '${python_host_version:-unknown}', but expected $PYTHON_VERSION"
    fi
    python_spec=$python_command
    printf 'Synchronizing the locked Python %s quality environment from %s...\n' \
      "$PYTHON_VERSION" "$python_command"
  else
    printf 'python%s is not on PATH. Provisioning uv-managed Python %s under %s...\n' \
      "$PYTHON_VERSION" \
      "$PYTHON_VERSION" "$(show_path "$STATE/uv-python")"
    if ! run_uv python install --no-bin "$PYTHON_VERSION"; then
      printf 'error: uv could not provision Python %s. No global or system install was attempted.\n' "$PYTHON_VERSION" >&2
      printf 'Install Python %s separately or retry with network access.\n' "$PYTHON_VERSION" >&2
      exit 1
    fi
    python_spec="$PYTHON_VERSION"
    printf 'Synchronizing the locked Python %s quality environment...\n' "$PYTHON_VERSION"
  fi
  if ! run_uv_project --project "$SUPPORT_DIR" sync --locked --python "$python_spec"; then
    printf 'error: uv sync failed. The lock, cache, or Python %s interpreter is missing or incompatible. No global or user installation was attempted.\n' "$PYTHON_VERSION" >&2
    printf 'Preserve any unverified state, check %s, and retry --install.\n' "$(show_path "$LOCK_FILE")" >&2
    exit 1
  fi
}

install_tools() {
  printf 'Installing project-local quality tools under %s\n' "$(show_path "$STATE")"
  prepare_installation_preflight_context
  if ! preflight_external_tools; then
    printf '\nerror: external prerequisites are missing or incompatible. Nothing was installed.\n' >&2
    exit 1
  fi
  cleanup_deadcode_preflight_tmp
  DEADCODE_PREFLIGHT_TMP=""
  use_go_state_root "$DEADCODE_ROOT"
  prepare_shellcheck_state
  prepare_pyrefly_state
  prepare_python_state
  prepare_deadcode_state
  printf '\nVerifying the prepared tools...\n'
  run_checks
}

# ---------------------------------------------------------------------------
# Option parsing
# ---------------------------------------------------------------------------

while [ "$#" -gt 0 ]; do
  case "$1" in
    --check)
      if [ "$MODE_SET" = "yes" ]; then
        die "choose only one of --check or --install"
      fi
      MODE="check"
      MODE_SET="yes"
      ;;
    --install)
      if [ "$MODE_SET" = "yes" ]; then
        die "choose only one of --check or --install"
      fi
      MODE="install"
      MODE_SET="yes"
      ;;
    -h | --help)
      usage
      exit 0
      ;;
    *)
      usage >&2
      die "unknown option: $1"
      ;;
  esac
  shift
done

# ---------------------------------------------------------------------------
# Host and checkout checks
# ---------------------------------------------------------------------------

case "$(uname -s)" in
  Darwin | Linux) ;;
  *)
    die "unsupported host '$(uname -s)'. Supported hosts are macOS and Linux"
    ;;
esac

case "$(uname -m)" in
  x86_64 | amd64 | arm64 | aarch64) ;;
  *)
    die "unsupported architecture '$(uname -m)'. Official ShellCheck archives support x86_64 and aarch64"
    ;;
esac

for required_file in go.mod ci/pyproject.toml ci/uv.lock; do
  if [ ! -e "$ROOT/$required_file" ]; then
    die "not a complete Valado checkout: missing $required_file"
  fi
done

# ---------------------------------------------------------------------------
# Execution
# ---------------------------------------------------------------------------

use_go_state_root "$DEADCODE_ROOT"

if [ "$MODE" = "install" ]; then
  install_tools
else
  run_checks
fi

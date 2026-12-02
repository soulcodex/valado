#!/bin/sh
set -eu

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

GO_VERSION="1.27.4"
GOLANGCI_LINT_VERSION="2.15.0"
RUMDL_VERSION="0.3.5"
SHELLCHECK_VERSION="0.11.0"
SHELLCHECK_DARWIN_ARM64_SHA256="56affdd8de5527894dca6dc3d7e0a99a873b0f004d7aabc30ae407d3f48b0a79"
SHELLCHECK_DARWIN_X86_64_SHA256="3c89db4edcab7cf1c27bff178882e0f6f27f7afdf54e859fa041fca10febe4c6"
SHELLCHECK_LINUX_ARM64_SHA256="12b331c1d2db6b9eb13cfca64306b1b157a86eb69db83023e261eaa7e7c14588"
SHELLCHECK_LINUX_X86_64_SHA256="8c3be12b05d5c177a04c29e3c78ce89ac86f1595681cab149b65b97c4e227198"
PYTHON_VERSION="3.12"
RUFF_VERSION="0.17.6"
PYMAXLINES_VERSION="0.7.0"
PYRIGHT_VERSION="1.1.414"
UV_VERSION="0.13.9"
NODE_MIN_MAJOR="14"

# These pins must match .github/workflows/validate.yml; tool behavior is
# configured by .github/release/pyproject.toml and
# .github/release/pyrightconfig.json.
SCRIPT_DIR=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
ROOT=$(CDPATH='' cd -- "$SCRIPT_DIR/.." && pwd)
# The .venv* name keeps pymaxlines discovery out; .gitignore covers Ruff.
STATE="$ROOT/.venv-quality"
NPM_DIR="$STATE/npm"
VENV_DIR="$STATE/python"
PYRIGHT_JS="$NPM_DIR/node_modules/pyright/index.js"
LOCAL_SHELLCHECK="$STATE/shellcheck/$SHELLCHECK_VERSION/shellcheck"
SHELLCHECK_TMP=""

MODE="check"
MODE_SET="no"
FAILURES=0
NODE_BIN=""

# ---------------------------------------------------------------------------
# Usage and diagnostics
# ---------------------------------------------------------------------------

usage() {
  cat <<'EOF'
Usage: scripts/setup.sh [--check | --install]

  --check    Verify required local quality tools without network access or
             installation (default).
  --install  Provision the checkout-local ShellCheck (when the system copy
             is missing or incompatible), Python environment, and npm Pyright
             package. Other external tools must already be installed.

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

trap cleanup_shellcheck_tmp 0
trap 'cleanup_shellcheck_tmp; exit 1' 1 2 15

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
    die "curl is required to provision ShellCheck $SHELLCHECK_VERSION; install curl and retry"
  fi
  if ! command -v tar >/dev/null 2>&1; then
    die "tar is required to extract ShellCheck $SHELLCHECK_VERSION; install tar and retry"
  fi
  if ! command -v sha256sum >/dev/null 2>&1 && ! command -v shasum >/dev/null 2>&1; then
    die "sha256sum or shasum is required to verify the ShellCheck archive; install a SHA-256 utility and retry"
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
          die "no official ShellCheck $SHELLCHECK_VERSION archive for macOS/$(uname -m); install it separately"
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
          die "no official ShellCheck $SHELLCHECK_VERSION archive for Linux/$(uname -m); install it separately"
          ;;
      esac
      ;;
    *)
      die "no official ShellCheck $SHELLCHECK_VERSION archive for $(uname -s)/$(uname -m); install it separately"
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
    die "could not download ShellCheck $SHELLCHECK_VERSION; check network access and retry"
  fi

  shellcheck_downloaded_sha=$(file_sha256 "$shellcheck_download") || die "could not compute the SHA-256 digest of the ShellCheck archive"
  if [ "$shellcheck_downloaded_sha" != "$shellcheck_expected_sha" ]; then
    die "ShellCheck archive checksum mismatch: expected $shellcheck_expected_sha, got ${shellcheck_downloaded_sha:-none}; nothing was installed"
  fi

  if ! tar -xJOf "$shellcheck_download" "shellcheck-v$SHELLCHECK_VERSION/shellcheck" >"$shellcheck_binary"; then
    die "could not extract shellcheck-v$SHELLCHECK_VERSION/shellcheck; verify tar supports xz archives"
  fi
  if [ ! -s "$shellcheck_binary" ]; then
    die "extracted ShellCheck binary is empty; nothing was installed"
  fi
  chmod 755 "$shellcheck_binary"
  shellcheck_binary_version=$(shellcheck_version_of "$shellcheck_binary") || shellcheck_binary_version=""
  if [ "$shellcheck_binary_version" != "$SHELLCHECK_VERSION" ]; then
    die "downloaded ShellCheck reports '${shellcheck_binary_version:-unknown}'; expected $SHELLCHECK_VERSION; nothing was installed"
  fi

  if [ -e "$LOCAL_SHELLCHECK" ]; then
    die "refusing to overwrite existing $(show_path "$LOCAL_SHELLCHECK"); remove it and rerun --install"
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
# External tool checks
# ---------------------------------------------------------------------------

check_go() {
  if ! command -v go >/dev/null 2>&1; then
    fail "Go: not found on PATH; install go$GO_VERSION separately"
    return
  fi
  go_actual=$(GOTOOLCHAIN=local go version 2>/dev/null | awk '{ print $3 }') || go_actual=""
  if [ "$go_actual" = "go$GO_VERSION" ]; then
    ok "Go go$GO_VERSION"
  else
    fail "Go: found '${go_actual:-unknown}'; require go$GO_VERSION (this script never changes GOTOOLCHAIN or installs Go)"
  fi
}

check_golangci_lint() {
  if ! command -v golangci-lint >/dev/null 2>&1; then
    fail "golangci-lint: not found on PATH; install $GOLANGCI_LINT_VERSION separately"
    return
  fi
  lint_actual=$(golangci-lint version --short 2>/dev/null) || lint_actual=""
  if [ "$lint_actual" = "$GOLANGCI_LINT_VERSION" ]; then
    ok "golangci-lint $GOLANGCI_LINT_VERSION"
  else
    fail "golangci-lint: found '${lint_actual:-unknown}'; require $GOLANGCI_LINT_VERSION"
  fi
}

check_rumdl() {
  if ! command -v rumdl >/dev/null 2>&1; then
    fail "rumdl: not found on PATH; install $RUMDL_VERSION separately"
    return
  fi
  rumdl_actual=$(rumdl --version 2>/dev/null) || rumdl_actual=""
  if [ "$rumdl_actual" = "rumdl $RUMDL_VERSION" ]; then
    ok "rumdl $RUMDL_VERSION"
  else
    fail "rumdl: found '${rumdl_actual:-unknown}'; require 'rumdl $RUMDL_VERSION'"
  fi
}

check_gpg() {
  if ! command -v gpg >/dev/null 2>&1; then
    fail "GPG: not found on PATH; install GnuPG (required by release-verifier tests; no credentials are read)"
    return
  fi
  gpg_actual=$(gpg --version 2>/dev/null | awk 'NR == 1 { print; exit }') || gpg_actual=""
  ok "GPG ${gpg_actual:-present}"
}

check_shellcheck() {
  if [ -e "$LOCAL_SHELLCHECK" ]; then
    if [ ! -x "$LOCAL_SHELLCHECK" ]; then
      fail "ShellCheck: project-local path $(show_path "$LOCAL_SHELLCHECK") is not executable; remove $(show_path "$STATE/shellcheck/$SHELLCHECK_VERSION") and rerun --install"
      return
    fi
    shellcheck_actual=$(shellcheck_version_of "$LOCAL_SHELLCHECK") || shellcheck_actual=""
    if [ "$shellcheck_actual" = "$SHELLCHECK_VERSION" ]; then
      ok "ShellCheck $SHELLCHECK_VERSION (project-local)"
    else
      fail "ShellCheck: project-local binary reports '${shellcheck_actual:-unknown}'; require $SHELLCHECK_VERSION (remove $(show_path "$STATE/shellcheck/$SHELLCHECK_VERSION") and rerun --install)"
    fi
    return
  fi
  if ! command -v shellcheck >/dev/null 2>&1; then
    fail "ShellCheck: not found on PATH or at $(show_path "$LOCAL_SHELLCHECK"); rerun --install to provision $SHELLCHECK_VERSION"
    return
  fi
  shellcheck_actual=$(shellcheck_version_of "$(command -v shellcheck)") || shellcheck_actual=""
  if [ "$shellcheck_actual" = "$SHELLCHECK_VERSION" ]; then
    ok "ShellCheck $SHELLCHECK_VERSION"
  else
    fail "ShellCheck: found '${shellcheck_actual:-unknown}'; require $SHELLCHECK_VERSION (rerun --install to provision the pinned binary)"
  fi
}

check_node() {
  if ! command -v node >/dev/null 2>&1; then
    NODE_BIN=""
    fail "Node.js: not found on PATH; Pyright $PYRIGHT_VERSION requires Node.js $NODE_MIN_MAJOR or newer"
    return
  fi
  NODE_BIN=$(command -v node)
  node_actual=$("$NODE_BIN" --version 2>/dev/null) || node_actual=""
  node_major=${node_actual#v}
  node_major=${node_major%%.*}
  case "$node_major" in
    "" | *[!0-9]*)
      fail "Node.js: found '${node_actual:-unknown}'; require $NODE_MIN_MAJOR or newer"
      ;;
    *)
      if [ "$node_major" -ge "$NODE_MIN_MAJOR" ]; then
        ok "Node.js ${node_actual:-unknown}"
      else
        fail "Node.js: found '${node_actual:-unknown}'; require $NODE_MIN_MAJOR or newer"
      fi
      ;;
  esac
}

check_npm() {
  if ! command -v npm >/dev/null 2>&1; then
    fail "npm: not found on PATH; required only by scripts/setup.sh --install"
    return
  fi
  npm_actual=$(npm --version 2>/dev/null) || npm_actual=""
  ok "npm ${npm_actual:-present} (install prerequisite)"
}

check_uv() {
  if ! command -v uv >/dev/null 2>&1; then
    fail "uv: not found on PATH; install uv $UV_VERSION separately (required by scripts/setup.sh --install)"
    return
  fi
  uv_actual=$(uv --version 2>/dev/null | awk '{ print $2 }') || uv_actual=""
  if [ "$uv_actual" = "$UV_VERSION" ]; then
    ok "uv $UV_VERSION"
  else
    fail "uv: found '${uv_actual:-unknown}'; require $UV_VERSION (this script never upgrades or downgrades uv)"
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
  check_node
  check_npm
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
    fail "$tool_name: not installed in $(show_path "$VENV_DIR"); run scripts/setup.sh --install"
    return
  fi
  if [ "$tool_name" = "pymaxlines" ]; then
    tool_actual=$(read_pymaxlines_version "$tool_path") || tool_actual=""
  else
    tool_actual=$("$tool_path" --version 2>/dev/null) || tool_actual=""
  fi
  if [ "$tool_actual" = "$tool_expected" ]; then
    ok "$tool_name $tool_expected"
  else
    fail "$tool_name: found '${tool_actual:-unknown}'; require '$tool_expected' (remove $(show_path "$VENV_DIR") and rerun --install)"
  fi
}

check_python_environment() {
  if [ ! -e "$VENV_DIR" ]; then
    fail "Python $PYTHON_VERSION environment: missing at $(show_path "$VENV_DIR"); run scripts/setup.sh --install"
    return
  fi
  if [ ! -x "$VENV_DIR/bin/python" ]; then
    fail "Python $PYTHON_VERSION environment: $(show_path "$VENV_DIR") is not a usable virtual environment; remove it and rerun --install"
    return
  fi
  python_actual=$("$VENV_DIR/bin/python" -c 'import sys; print(f"{sys.version_info.major}.{sys.version_info.minor}")' 2>/dev/null) || python_actual=""
  if [ "$python_actual" = "$PYTHON_VERSION" ]; then
    ok "Python $PYTHON_VERSION environment"
  else
    fail "Python environment: found '${python_actual:-unknown}'; require $PYTHON_VERSION (remove $(show_path "$VENV_DIR") and rerun --install)"
  fi
  check_venv_tool "Ruff" "$VENV_DIR/bin/ruff" "ruff $RUFF_VERSION"
  check_venv_tool "pymaxlines" "$VENV_DIR/bin/pymaxlines" "pymaxlines $PYMAXLINES_VERSION"
}

check_pyright() {
  if [ ! -f "$PYRIGHT_JS" ]; then
    fail "Pyright $PYRIGHT_VERSION: missing at $(show_path "$PYRIGHT_JS"); run scripts/setup.sh --install"
    return
  fi
  if [ -z "$NODE_BIN" ]; then
    fail "Pyright $PYRIGHT_VERSION: cannot verify without Node.js"
    return
  fi
  pyright_actual=$("$NODE_BIN" "$PYRIGHT_JS" --version 2>/dev/null) || pyright_actual=""
  if [ "$pyright_actual" = "pyright $PYRIGHT_VERSION" ]; then
    ok "Pyright $PYRIGHT_VERSION"
  else
    fail "Pyright: found '${pyright_actual:-unknown}'; require 'pyright $PYRIGHT_VERSION' (remove $(show_path "$NPM_DIR") and rerun --install)"
  fi
}

run_checks() {
  FAILURES=0
  NODE_BIN=""
  printf 'Checking required local quality tools (offline, read-only).\n'
  check_external_tools yes
  printf '\nProject-local tools\n'
  check_python_environment
  check_pyright
  if [ "$FAILURES" -eq 0 ]; then
    printf '\nAll required local quality tools are ready.\n'
    return 0
  fi
  printf '\n%d required check(s) failed.\n' "$FAILURES" >&2
  printf 'Provision project-local ShellCheck, Python, and Pyright tools with scripts/setup.sh --install; install other missing external tools separately.\n' >&2
  printf 'Commands and recovery are documented in docs/dev/LOCAL_QUALITY_SETUP.md.\n' >&2
  return 1
}

# ---------------------------------------------------------------------------
# Provisioning
# ---------------------------------------------------------------------------

preflight_external_tools() {
  FAILURES=0
  NODE_BIN=""
  check_external_tools no
  [ "$FAILURES" -eq 0 ]
}

npm_state_ok() {
  [ -f "$PYRIGHT_JS" ] || return 1
  [ -n "$NODE_BIN" ] || return 1
  npm_state_version=$("$NODE_BIN" "$PYRIGHT_JS" --version 2>/dev/null) || return 1
  [ "$npm_state_version" = "pyright $PYRIGHT_VERSION" ]
}

python_state_ok() {
  [ -x "$VENV_DIR/bin/python" ] || return 1
  python_state_version=$("$VENV_DIR/bin/python" -c 'import sys; print(f"{sys.version_info.major}.{sys.version_info.minor}")' 2>/dev/null) || return 1
  [ "$python_state_version" = "$PYTHON_VERSION" ] || return 1
  ruff_state_version=$("$VENV_DIR/bin/ruff" --version 2>/dev/null) || return 1
  [ "$ruff_state_version" = "ruff $RUFF_VERSION" ] || return 1
  pymaxlines_state_version=$(read_pymaxlines_version "$VENV_DIR/bin/pymaxlines") || return 1
  [ "$pymaxlines_state_version" = "pymaxlines $PYMAXLINES_VERSION" ]
}

prepare_npm_state() {
  if [ -e "$NPM_DIR" ]; then
    if npm_state_ok; then
      printf 'npm state already prepared at %s\n' "$(show_path "$NPM_DIR")"
      return 0
    fi
    printf 'error: existing npm state at %s is not a compatible pyright %s installation.\n' \
      "$(show_path "$NPM_DIR")" "$PYRIGHT_VERSION" >&2
    printf 'Remove only that directory, then rerun --install: rm -rf %s\n' \
      "$(show_path "$NPM_DIR")" >&2
    exit 1
  fi
  mkdir -p "$NPM_DIR"
  cp "$ROOT/.github/release/package.json" "$ROOT/.github/release/package-lock.json" "$NPM_DIR/"
  printf 'Installing pyright %s with npm ci from package-lock.json...\n' "$PYRIGHT_VERSION"
  if ! (
    CDPATH='' cd -- "$NPM_DIR" &&
      NPM_CONFIG_UPDATE_NOTIFIER=false npm ci \
        --ignore-scripts \
        --omit=optional \
        --no-audit \
        --no-fund \
        --registry=https://registry.npmjs.org/ \
        --cache "$STATE/npm-cache"
  ); then
    printf 'error: npm ci failed. No fallback was attempted.\n' >&2
    printf 'Remove %s and rerun --install after checking network and npm registry access.\n' \
      "$(show_path "$NPM_DIR")" >&2
    exit 1
  fi
}

prepare_python_state() {
  if [ -e "$VENV_DIR" ]; then
    if python_state_ok; then
      printf 'Python state already prepared at %s\n' "$(show_path "$VENV_DIR")"
      return 0
    fi
    printf 'error: existing Python environment at %s is not a compatible Python %s, Ruff %s and pymaxlines %s environment.\n' \
      "$(show_path "$VENV_DIR")" "$PYTHON_VERSION" "$RUFF_VERSION" "$PYMAXLINES_VERSION" >&2
    printf 'Remove only that directory, then rerun --install: rm -rf %s\n' \
      "$(show_path "$VENV_DIR")" >&2
    exit 1
  fi
  mkdir -p "$STATE"
  if command -v "python$PYTHON_VERSION" >/dev/null 2>&1; then
    python_command=$(command -v "python$PYTHON_VERSION")
    python_host_version=$("$python_command" -c 'import sys; print(f"{sys.version_info.major}.{sys.version_info.minor}")' 2>/dev/null) || python_host_version=""
    if [ "$python_host_version" != "$PYTHON_VERSION" ]; then
      die "python$PYTHON_VERSION reports '${python_host_version:-unknown}'; expected $PYTHON_VERSION"
    fi
    python_spec=$python_command
    printf 'Creating Python %s environment from %s...\n' "$PYTHON_VERSION" "$python_command"
  else
    printf 'python%s is not on PATH; provisioning uv-managed Python %s under %s...\n' \
      "$PYTHON_VERSION" \
      "$PYTHON_VERSION" "$(show_path "$STATE/uv-python")"
    if ! run_uv python install --no-bin "$PYTHON_VERSION"; then
      printf 'error: uv could not provision Python %s. No global or system install was attempted.\n' "$PYTHON_VERSION" >&2
      printf 'Install Python %s separately or retry with network access.\n' "$PYTHON_VERSION" >&2
      exit 1
    fi
    python_spec="$PYTHON_VERSION"
  fi
  if ! run_uv venv --python "$python_spec" "$VENV_DIR"; then
    printf 'error: uv venv failed. Remove %s and retry.\n' "$(show_path "$VENV_DIR")" >&2
    exit 1
  fi
  printf 'Installing Ruff %s and pymaxlines %s as wheels into the environment...\n' \
    "$RUFF_VERSION" "$PYMAXLINES_VERSION"
  if ! run_uv pip install \
    --python "$VENV_DIR/bin/python" \
    --only-binary :all: \
    --no-cache \
    "ruff==$RUFF_VERSION" \
    "pymaxlines==$PYMAXLINES_VERSION"; then
    printf 'error: uv pip install failed. No global or user installation was attempted.\n' >&2
    printf 'Remove %s and retry after checking PyPI access or a host Python %s install.\n' \
      "$(show_path "$VENV_DIR")" "$PYTHON_VERSION" >&2
    exit 1
  fi
}

install_tools() {
  printf 'Installing project-local quality tools under %s\n' "$(show_path "$STATE")"
  if ! preflight_external_tools; then
    printf '\nerror: external prerequisites are missing or incompatible; nothing was installed.\n' >&2
    exit 1
  fi
  prepare_shellcheck_state
  prepare_npm_state
  prepare_python_state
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
    die "unsupported host '$(uname -s)'; supported hosts are macOS and Linux"
    ;;
esac

case "$(uname -m)" in
  x86_64 | amd64 | arm64 | aarch64) ;;
  *)
    die "unsupported architecture '$(uname -m)'; official ShellCheck archives support x86_64 and aarch64"
    ;;
esac

for required_file in go.mod .github/release/pyproject.toml .github/release/package.json .github/release/package-lock.json .github/release/pyrightconfig.json; do
  if [ ! -e "$ROOT/$required_file" ]; then
    die "not a complete Valado checkout: missing $required_file"
  fi
done

# ---------------------------------------------------------------------------
# Execution
# ---------------------------------------------------------------------------

if [ "$MODE" = "install" ]; then
  install_tools
else
  run_checks
fi

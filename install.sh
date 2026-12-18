#!/bin/sh
set -eu

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

DEFAULT_VERSION="v0.2.2" # x-release-please-version
EXPECTED_PRIMARY_FINGERPRINT="1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB"
EXPECTED_SIGNING_SUBKEY_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D"
EXPECTED_PUBLIC_KEY_SHA256="030ce2568ab391b652e61ccc98f1acf6851d3c6df14e59ba219afc58b2bdf48b"
REPOSITORY_URL="https://github.com/soulcodex/valado"
RAW_SOURCE_URL="https://raw.githubusercontent.com/soulcodex/valado"
MANIFEST_NAME="SHA256SUMS"
SIGNATURE_NAME="SHA256SUMS.sig"
TYPESCRIPT_MANIFEST_NAME="TYPESCRIPT_SHA256SUMS"
TYPESCRIPT_SIGNATURE_NAME="TYPESCRIPT_SHA256SUMS.sig"
TYPESCRIPT_PROFILE_ID="oxc-static-v1"
TYPESCRIPT_BINARY_MEMBER="bin/valado-typescript-collector"
TYPESCRIPT_REQUIRED_MEMBERS="bin/valado-typescript-collector|profile.json|build.json|"
TYPESCRIPT_REQUIRED_MEMBERS="${TYPESCRIPT_REQUIRED_MEMBERS}LICENSE|NOTICE|THIRD_PARTY_NOTICES.md"
TYPESCRIPT_V2_RUST_DIR="third_party/licenses/rust/rust-1.100.1"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_DIR}/COPYRIGHT-library.html"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/Apache-2.0.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/BSD-2-Clause.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/CC-BY-SA-4.0.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/GCC-exception-3.1.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/GPL-2.0-only.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/GPL-3.0-or-later.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/ISC.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/LLVM-exception.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/MIT.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/NCSA.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/OFL-1.1.txt"
TYPESCRIPT_V2_RUST_MEMBERS="${TYPESCRIPT_V2_RUST_MEMBERS}|${TYPESCRIPT_V2_RUST_DIR}/licenses/Unicode-3.0.txt"

# ---------------------------------------------------------------------------
# Diagnostics
# ---------------------------------------------------------------------------

die() {
  printf 'install.sh: %s\n' "$*" >&2
  if [ "${typescript_phase:-0}" -eq 1 ]; then
    report_typescript_failure
  fi
  exit 1
}

report_typescript_failure() {
  printf 'install.sh: the TypeScript collector was not prepared\n' >&2
  if [ "${core_installed:-0}" -eq 1 ]; then
    printf 'install.sh: the valado core remains installed at %s\n' "$destination" >&2
  else
    printf 'install.sh: the valado core was not installed\n' >&2
  fi
  if [ -n "${typescript_stage_dir:-}" ]; then
    printf 'install.sh: TypeScript staging path: %s\n' "$typescript_stage_dir" >&2
  fi
}

usage_error() {
  printf 'install.sh: %s\n' "$*" >&2
  printf "Try 'install.sh --help' for usage.\n" >&2
  exit 2
}

# ---------------------------------------------------------------------------
# Help
# ---------------------------------------------------------------------------

usage() {
  cat <<EOF
Usage: install.sh [options]

Install the valado CLI from a versioned GitHub release.

Options:
  --version vX.Y.Z     Release tag to install (default: ${DEFAULT_VERSION})
  --adapter ADAPTER    Analysis to prepare: go (default) or typescript
  --bin-dir DIR        Directory for the valado binary (default: \$HOME/.local/bin)
  --strict-signature   Verify ${SIGNATURE_NAME} with the pinned release key
  --force              Replace an existing valado binary and collector family
  -h, --help           Show this help

The default checks the selected archive against ${MANIFEST_NAME} from the same
release. That detects corruption, but checksums from the same source do not
authenticate the publisher.

--strict-signature fetches the tag-pinned release/public.asc, imports it into
an isolated temporary GnuPG home, verifies the detached signature, and then
verifies the selected archive. The pinned primary key fingerprint is:

  ${EXPECTED_PRIMARY_FINGERPRINT}

This script and that fingerprint are a trust root. They do not authenticate
themselves. Compare the fingerprint through an independent channel when that
matters.

--adapter typescript additionally prepares the matching prebuilt TypeScript
facts collector at \$XDG_DATA_HOME/valado/tools/typescript/${TYPESCRIPT_PROFILE_ID},
falling back to \$HOME/.local/share. It fetches and verifies
valado-typescript_<version>_<os>_<arch>.tar.gz against
${TYPESCRIPT_MANIFEST_NAME} and its detached signature from the same release. gpg is
required for this adapter even without --strict-signature. The collector is
prepared, not executed. Valado admits it when a check runs. The default adapter
installs only the valado core with built-in Go analysis.

Supported hosts: Darwin and Linux on amd64 and arm64. The installer never uses
sudo, edits shell startup files, or writes global caches.
EOF
}

# ---------------------------------------------------------------------------
# Option parsing
# ---------------------------------------------------------------------------

version=$DEFAULT_VERSION
adapter=go
bin_dir=
strict_signature=0
force=0

parse_options() {
  while [ "$#" -gt 0 ]; do
    case $1 in
      --version)
        [ "$#" -ge 2 ] || usage_error "--version requires a value"
        version=$2
        shift 2
        ;;
      --version=*)
        version=${1#*=}
        shift
        ;;
      --adapter)
        [ "$#" -ge 2 ] || usage_error "--adapter requires a value"
        adapter=$2
        shift 2
        ;;
      --adapter=*)
        adapter=${1#*=}
        shift
        ;;
      --bin-dir)
        [ "$#" -ge 2 ] || usage_error "--bin-dir requires a value"
        bin_dir=$2
        shift 2
        ;;
      --bin-dir=*)
        bin_dir=${1#*=}
        shift
        ;;
      --strict-signature)
        strict_signature=1
        shift
        ;;
      --force)
        force=1
        shift
        ;;
      -h | --help)
        usage
        exit 0
        ;;
      --)
        shift
        [ "$#" -eq 0 ] || usage_error "unexpected argument: $1"
        ;;
      -*)
        usage_error "unknown option: $1"
        ;;
      *)
        usage_error "unexpected argument: $1"
        ;;
    esac
  done
}

# ---------------------------------------------------------------------------
# Version and destination
# ---------------------------------------------------------------------------

validate_adapter() {
  case $adapter in
    go) ;;
    typescript) ;;
    '') usage_error "--adapter requires go or typescript" ;;
    *) usage_error "unknown adapter: $adapter (supported: go, typescript)" ;;
  esac
}

validate_version() {
  case $version in
    v*) ;;
    *) usage_error "version must be a vX.Y.Z release tag: $version" ;;
  esac

  version_number=${version#v}
  major=${version_number%%.*}
  remainder=${version_number#*.}
  minor=${remainder%%.*}
  patch=${remainder#*.}
  [ "$remainder" != "$version_number" ] || usage_error "version must be a vX.Y.Z release tag: $version"
  [ "$patch" != "$remainder" ] || usage_error "version must be a vX.Y.Z release tag: $version"
  case $major in
    '' | *[!0-9]*) usage_error "version must be a vX.Y.Z release tag: $version" ;;
  esac
  case $minor in
    '' | *[!0-9]*) usage_error "version must be a vX.Y.Z release tag: $version" ;;
  esac
  case $patch in
    '' | *[!0-9]*) usage_error "version must be a vX.Y.Z release tag: $version" ;;
  esac
}

resolve_bin_dir() {
  if [ -z "$bin_dir" ]; then
    [ -n "${HOME:-}" ] || die "HOME is not set. Pass --bin-dir"
    bin_dir=$HOME/.local/bin
  fi
}

# ---------------------------------------------------------------------------
# Host platform
# ---------------------------------------------------------------------------

select_platform() {
  uname_system=$(uname -s 2>/dev/null) || die "cannot determine the operating system with uname"
  uname_machine=$(uname -m 2>/dev/null) || die "cannot determine the architecture with uname"

  case $uname_system in
    Darwin) target_os=darwin ;;
    Linux) target_os=linux ;;
    *) die "unsupported operating system: $uname_system (supported: Darwin, Linux)" ;;
  esac

  case $uname_machine in
    x86_64 | amd64) target_arch=amd64 ;;
    arm64 | aarch64) target_arch=arm64 ;;
    *) die "unsupported architecture: $uname_machine (supported: x86_64, amd64, arm64, aarch64)" ;;
  esac
}

# ---------------------------------------------------------------------------
# Release archive names
# ---------------------------------------------------------------------------

set_archive_names() {
  archive_name="valado_${version_number}_${target_os}_${target_arch}.tar.gz"
  expected_names="valado_${version_number}_darwin_amd64.tar.gz|"
  expected_names="${expected_names}valado_${version_number}_darwin_arm64.tar.gz|"
  expected_names="${expected_names}valado_${version_number}_linux_amd64.tar.gz|"
  expected_names="${expected_names}valado_${version_number}_linux_arm64.tar.gz"

  typescript_archive_name="valado-typescript_${version_number}_${target_os}_${target_arch}.tar.gz"
  typescript_expected_names="valado-typescript_${version_number}_darwin_amd64.tar.gz|"
  typescript_expected_names="${typescript_expected_names}valado-typescript_${version_number}_darwin_arm64.tar.gz|"
  typescript_expected_names="${typescript_expected_names}valado-typescript_${version_number}_linux_amd64.tar.gz|"
  typescript_expected_names="${typescript_expected_names}valado-typescript_${version_number}_linux_arm64.tar.gz"
}

# ---------------------------------------------------------------------------
# TypeScript collector destination
# ---------------------------------------------------------------------------

canonical_directory() {
  canonical_target=$1
  canonical_suffix=
  while [ -n "$canonical_target" ] && [ "$canonical_target" != "/" ]; do
    case $canonical_target in
      */) canonical_target=${canonical_target%/} ;;
      *) break ;;
    esac
  done
  while [ -n "$canonical_target" ] && [ ! -d "$canonical_target" ]; do
    canonical_component=${canonical_target##*/}
    [ -n "$canonical_component" ] || return 1
    canonical_suffix=/$canonical_component$canonical_suffix
    canonical_parent=${canonical_target%/*}
    if [ "$canonical_parent" = "$canonical_target" ]; then
      canonical_target=
    elif [ -z "$canonical_parent" ]; then
      case $canonical_target in
        /*) canonical_target=/ ;;
        *) canonical_target= ;;
      esac
    else
      canonical_target=$canonical_parent
    fi
  done
  [ -n "$canonical_target" ] || canonical_target=.
  canonical_resolved=$(cd -P "$canonical_target" 2>/dev/null && pwd -P) || return 1
  if [ "$canonical_resolved" = "/" ]; then
    printf '/%s\n' "${canonical_suffix#/}"
  else
    printf '%s%s\n' "$canonical_resolved" "$canonical_suffix"
  fi
}

check_typescript_selection() {
  [ -e "$typescript_final" ] || [ -L "$typescript_final" ] || return 0
  [ "$force" -eq 1 ] \
    || die "TypeScript collector family already exists: $typescript_final (use --force to replace)"
  [ -d "$typescript_final" ] && [ ! -L "$typescript_final" ] \
    || die "TypeScript collector family is not an ordinary directory: $typescript_final"
}

refuse_homebrew_bin_dir() {
  if [ ! -d "$bin_dir" ]; then
    case /$bin_dir/ in
      */../* | */./*)
        die "cannot resolve a bin directory containing dot components: $bin_dir"
        ;;
    esac
  fi
  canonical_bin_dir=$(canonical_directory "$bin_dir") \
    || die "cannot resolve the bin directory: $bin_dir"
  case $canonical_bin_dir in
    */Cellar/valado/?*)
      die "refusing to write into the Homebrew Cellar valado layout: $canonical_bin_dir"
      ;;
  esac
}

resolve_typescript_destination() {
  [ "$adapter" = typescript ] || return 0

  typescript_base=${XDG_DATA_HOME:-}
  if [ -z "$typescript_base" ]; then
    [ -n "${HOME:-}" ] || die "HOME is not set and XDG_DATA_HOME is unset"
    typescript_base=$HOME/.local/share
  fi
  case $typescript_base in
    /*) ;;
    *) die "XDG_DATA_HOME must be an absolute path: $typescript_base" ;;
  esac
  if [ ! -d "$typescript_base" ] && { [ -e "$typescript_base" ] || [ -L "$typescript_base" ]; }; then
    die "XDG_DATA_HOME is not a directory: $typescript_base"
  fi

  typescript_parent=$typescript_base/valado/tools/typescript
  typescript_final=$typescript_parent/$TYPESCRIPT_PROFILE_ID
  check_typescript_selection
  refuse_homebrew_bin_dir
}

# ---------------------------------------------------------------------------
# Required tools
# ---------------------------------------------------------------------------

require_tools() {
  for required_tool in awk tr wc; do
    command -v "$required_tool" >/dev/null 2>&1 || die "$required_tool is required"
  done
  command -v curl >/dev/null 2>&1 || die "curl is required"
  command -v tar >/dev/null 2>&1 || die "tar is required"
  command -v mktemp >/dev/null 2>&1 || die "mktemp is required"

  if ! command -v sha256sum >/dev/null 2>&1 \
    && ! command -v shasum >/dev/null 2>&1 \
    && ! command -v openssl >/dev/null 2>&1; then
    die "no SHA-256 tool found. Install sha256sum, shasum, or openssl"
  fi

  if [ "$adapter" = typescript ]; then
    command -v gpg >/dev/null 2>&1 || die "gpg is required for --adapter typescript"
  elif [ "$strict_signature" -eq 1 ]; then
    command -v gpg >/dev/null 2>&1 || die "gpg is required for --strict-signature"
  fi
}

# ---------------------------------------------------------------------------
# Temporary state and cleanup
# ---------------------------------------------------------------------------

typescript_restore_previous() {
  [ -n "${typescript_previous:-}" ] || return 1
  [ -d "$typescript_previous" ] || return 1
  [ -n "${typescript_final:-}" ] || return 1
  if [ -e "$typescript_final" ] || [ -L "$typescript_final" ]; then
    return 1
  fi
  mv "$typescript_previous" "$typescript_final" 2>/dev/null || return 1
  typescript_previous=
  return 0
}

handle_signal() {
  if [ "${typescript_phase:-0}" -eq 1 ]; then
    report_typescript_failure
  fi
  cleanup
  exit 1
}

cleanup() {
  if [ -n "${typescript_stage_dir:-}" ] && [ -d "$typescript_stage_dir" ]; then
    if [ -n "${typescript_previous:-}" ] && [ -d "$typescript_previous" ]; then
      if ! typescript_restore_previous; then
        printf 'install.sh: retained the previous TypeScript collector at %s\n' \
          "$typescript_previous" >&2
      fi
    fi
    if [ -z "${typescript_previous:-}" ] || [ ! -d "$typescript_previous" ]; then
      rm -rf "$typescript_stage_dir" 2>/dev/null || :
    fi
  fi
  if [ -n "${gpg_home:-}" ] && [ -d "$gpg_home" ]; then
    if command -v gpgconf >/dev/null 2>&1; then
      gpgconf --homedir "$gpg_home" --kill all >/dev/null 2>&1 || :
    fi
    rm -rf "$gpg_home" 2>/dev/null || :
  fi
  if [ -n "${stage_dir:-}" ] && [ -d "$stage_dir" ]; then
    rm -rf "$stage_dir" 2>/dev/null || :
  fi
  if [ -n "${work_dir:-}" ] && [ -d "$work_dir" ]; then
    rm -rf "$work_dir" 2>/dev/null || :
  fi
}

# ---------------------------------------------------------------------------
# Downloads and checksums
# ---------------------------------------------------------------------------

fetch() {
  fetch_url=$1
  fetch_path=$2
  if ! curl -q --fail --silent --show-error --location \
    --proto '=https' --proto-redir '=https' \
    --output "$fetch_path" "$fetch_url"; then
    die "download failed: $fetch_url"
  fi
  [ -f "$fetch_path" ] && [ ! -L "$fetch_path" ] || die "download did not create a regular file: $fetch_url"
}

sha256_file() {
  sha256_path=$1
  if command -v sha256sum >/dev/null 2>&1; then
    sha256_output=$(LC_ALL=C sha256sum "$sha256_path") || die "sha256sum failed for $sha256_path"
    sha256_digest=${sha256_output%% *}
  elif command -v shasum >/dev/null 2>&1; then
    sha256_output=$(LC_ALL=C shasum -a 256 "$sha256_path") || die "shasum failed for $sha256_path"
    sha256_digest=${sha256_output%% *}
  elif command -v openssl >/dev/null 2>&1; then
    sha256_output=$(LC_ALL=C openssl dgst -sha256 "$sha256_path") || die "openssl failed for $sha256_path"
    sha256_digest=${sha256_output##* }
  else
    die "no SHA-256 tool found. Install sha256sum, shasum, or openssl"
  fi
  case $sha256_digest in
    *[!0-9a-f]*) die "SHA-256 tool returned an unexpected digest for $sha256_path" ;;
  esac
  [ "${#sha256_digest}" -eq 64 ] || die "SHA-256 tool returned an unexpected digest for $sha256_path"
  printf '%s\n' "$sha256_digest"
}

validate_manifest() {
  checksum_file=$1
  checksum_expected_names=$2
  checksum_selected_name=$3
  [ -f "$checksum_file" ] && [ ! -L "$checksum_file" ] \
    || die "checksum manifest is missing or not a regular file"

  checksum_bytes=$(wc -c <"$checksum_file" | tr -d ' ')
  checksum_text_bytes=$(LC_ALL=C tr -d '\000' <"$checksum_file" | wc -c | tr -d ' ')
  [ "$checksum_bytes" -eq "$checksum_text_bytes" ] || die "checksum manifest contains a NUL byte"

  checksum_digest=$(LC_ALL=C awk -F '  ' \
    -v expected_names="$checksum_expected_names" \
    -v selected_name="$checksum_selected_name" '
    BEGIN {
      expected_count = split(expected_names, names, "|")
    }
    {
      if (NF != 2 || length($1) != 64 || $1 !~ /^[0-9a-f]+$/) {
        bad = 1
        next
      }
      records++
      matched = 0
      for (i = 1; i <= expected_count; i++) {
        if ($2 == names[i]) {
          counts[i]++
          matched = 1
        }
      }
      if (!matched) {
        unexpected = 1
      }
      if ($2 == selected_name) {
        digest = $1
      }
    }
    END {
      if (bad || unexpected || records != expected_count) {
        exit 1
      }
      for (i = 1; i <= expected_count; i++) {
        if (counts[i] != 1) {
          exit 1
        }
      }
      if (digest == "") {
        exit 1
      }
      print digest
    }
  ' "$checksum_file") \
    || die "checksum manifest must contain exactly one valid entry for each expected archive"

  case $checksum_digest in
    *[!0-9a-f]*) die "checksum manifest contains an unexpected digest" ;;
  esac
  [ "${#checksum_digest}" -eq 64 ] || die "checksum manifest contains an unexpected digest"
  printf '%s\n' "$checksum_digest"
}

# ---------------------------------------------------------------------------
# Optional signature verification
# ---------------------------------------------------------------------------

gpg_run() {
  LC_ALL=C gpg --homedir "$gpg_home" --batch --no-tty \
    --no-auto-key-retrieve "$@"
}

verify_public_key_binding() {
  if ! gpg_run --with-colons --check-sigs "$EXPECTED_PRIMARY_FINGERPRINT" \
    >"$work_dir/gpg-keys.txt" 2>"$work_dir/gpg-keys.err"; then
    die "release public key is not the expected key"
  fi

  if ! LC_ALL=C awk -F: \
    -v primary="$EXPECTED_PRIMARY_FINGERPRINT" \
    -v subkey="$EXPECTED_SIGNING_SUBKEY_FINGERPRINT" '
      $1 == "pub" || $1 == "sub" {
        kind = $1
        capabilities = $12
        next
      }
      $1 == "fpr" {
        fingerprint = toupper($10)
        if (kind == "pub" && fingerprint == primary) {
          primaries++
        } else if (kind == "sub" && fingerprint == subkey) {
          subkeys++
          subkey_capabilities = capabilities
        }
        next
      }
      $1 == "sig" {
        if ($2 == "!") {
          for (i = 1; i <= NF; i++) {
            if (toupper($i) == primary) {
              if (kind == "pub") {
                self_signed = 1
              } else if (kind == "sub") {
                bound = 1
              }
            }
          }
        }
        next
      }
      END {
        if (primaries != 1 || subkeys != 1) {
          exit 1
        }
        if (index(subkey_capabilities, "s") == 0) {
          exit 1
        }
        if (!self_signed || !bound) {
          exit 1
        }
      }
    ' "$work_dir/gpg-keys.txt"; then
    die "release public key does not contain the expected primary key and bound signing subkey"
  fi
}

verify_gpg_status() {
  status_signature=$1
  status_manifest=$2
  status_file=$work_dir/gpg-status.txt

  if gpg_run --status-fd 1 --verify "$status_signature" "$status_manifest" \
    >"$status_file" 2>"$work_dir/gpg-verify.err"; then
    gpg_verify_exit=0
  else
    gpg_verify_exit=$?
  fi

  [ -s "$status_file" ] || die "GPG did not report a signature status"

  if ! LC_ALL=C awk \
    -v primary="$EXPECTED_PRIMARY_FINGERPRINT" \
    -v subkey="$EXPECTED_SIGNING_SUBKEY_FINGERPRINT" '
      $1 != "[GNUPG:]" {
        next
      }
      $2 ~ /^(BADSIG|ERRSIG|EXPSIG|EXPKEYSIG|REVKEYSIG|NO_PUBKEY|FAILURE)$/ {
        bad = 1
      }
      $2 == "VALIDSIG" {
        valid++
        if (toupper($3) != subkey) {
          bad_subkey = 1
        }
        if (toupper($NF) != primary) {
          bad_primary = 1
        }
        if (NF < 12) {
          short_status = 1
        }
      }
      END {
        if (bad || short_status || valid != 1 || bad_subkey || bad_primary) {
          exit 1
        }
      }
    ' "$status_file"; then
    die "GPG did not report exactly one valid signature from the pinned release key"
  fi

  [ "$gpg_verify_exit" -eq 0 ] || die "GPG rejected the checksum signature"
}

ensure_release_trust() {
  [ -z "${gpg_home:-}" ] || return 0

  public_key_path=$work_dir/public.asc
  fetch "$RAW_SOURCE_URL/$version/release/public.asc" "$public_key_path"

  public_key_digest=$(sha256_file "$public_key_path") || exit 1
  [ "$public_key_digest" = "$EXPECTED_PUBLIC_KEY_SHA256" ] \
    || die "release public key does not match the pinned digest"

  gpg_home=$(mktemp -d /tmp/valado-gpg.XXXXXX) \
    || die "cannot create the isolated GnuPG home"
  chmod 0700 "$gpg_home" || die "cannot secure the isolated GnuPG home"
  unset GPG_AGENT_INFO
  GNUPGHOME=$gpg_home
  export GNUPGHOME

  if ! gpg_run --import "$public_key_path" >/dev/null 2>"$work_dir/gpg-import.err"; then
    die "cannot import the release public key"
  fi

  verify_public_key_binding
}

verify_signature() {
  manifest_path=$1
  signature_name=$2

  ensure_release_trust
  signature_path=$work_dir/$signature_name
  fetch "$REPOSITORY_URL/releases/download/$version/$signature_name" "$signature_path"
  verify_gpg_status "$signature_path" "$manifest_path"
}

# ---------------------------------------------------------------------------
# Archive validation and installation
# ---------------------------------------------------------------------------

validate_archive() {
  archive_path=$1
  if ! archive_listing=$(LC_ALL=C tar -tzf "$archive_path" 2>"$work_dir/tar-list.err"); then
    die "cannot read the release archive"
  fi
  archive_members=$(printf '%s\n' "$archive_listing" | LC_ALL=C awk '
    $0 == "valado" {
      count++
    }
    END {
      print count + 0
    }
  ')
  [ "$archive_members" -eq 1 ] || die "release archive must contain exactly one valado entry"

  if ! archive_details=$(LC_ALL=C tar -tvzf "$archive_path" 2>"$work_dir/tar-detail.err"); then
    die "cannot read the release archive"
  fi
  if ! printf '%s\n' "$archive_details" | LC_ALL=C awk '
    {
      type = substr($0, 1, 1)
      if (type == "h" || type == "l") {
        bad = 1
      }
      if ($NF == "valado") {
        found++
        if (type != "-") {
          bad = 1
        }
      }
    }
    END {
      if (found != 1 || bad) {
        exit 1
      }
    }
  '; then
    die "release archive valado entry is not a regular file"
  fi
}

install_archive() {
  archive_path=$1
  extract_dir=$work_dir/extract
  mkdir "$extract_dir" || die "cannot create the extraction directory"

  validate_archive "$archive_path"

  if ! LC_ALL=C tar -xzf "$archive_path" -C "$extract_dir" valado \
    >/dev/null 2>"$work_dir/tar-extract.err"; then
    die "cannot extract valado from the release archive"
  fi
  [ -f "$extract_dir/valado" ] && [ ! -L "$extract_dir/valado" ] \
    || die "release archive valado entry is not a regular file"
  if ! valado_links=$(stat -c '%h' "$extract_dir/valado" 2>/dev/null); then
    if ! valado_links=$(stat -f '%l' "$extract_dir/valado" 2>/dev/null); then
      die "cannot inspect the extracted valado binary"
    fi
  fi
  [ "$valado_links" -eq 1 ] || die "release archive valado entry is not a regular file"

  mkdir -p "$bin_dir" || die "cannot create the bin directory: $bin_dir"
  stage_dir=$(mktemp -d "$bin_dir/.valado-install.XXXXXX") \
    || die "cannot create a staging directory in $bin_dir"
  mv "$extract_dir/valado" "$stage_dir/valado" || die "cannot stage the valado binary"
  chmod 0755 "$stage_dir/valado" || die "cannot set the executable mode on the staged binary"

  destination=$bin_dir/valado
  if [ -e "$destination" ] || [ -L "$destination" ]; then
    [ "$force" -eq 1 ] || die "destination already exists: $destination (use --force to replace)"
    if [ -d "$destination" ]; then
      die "destination is a directory: $destination"
    fi
  fi

  if [ "$force" -eq 1 ]; then
    mv -f "$stage_dir/valado" "$destination" || die "cannot replace $destination"
  else
    mv "$stage_dir/valado" "$destination" || die "cannot install $destination"
  fi
  rm -rf "$stage_dir" 2>/dev/null || :
  stage_dir=
}

# ---------------------------------------------------------------------------
# TypeScript collector validation, staging and activation
# ---------------------------------------------------------------------------

validate_typescript_archive() {
  typescript_archive_path=$1
  typescript_listing_path=$work_dir/typescript-list.txt
  if ! LC_ALL=C tar -tzf "$typescript_archive_path" \
    >"$typescript_listing_path" 2>"$work_dir/typescript-tar-list.err"; then
    die "cannot read the TypeScript collector archive"
  fi
  [ -s "$typescript_listing_path" ] || die "TypeScript collector archive is empty"

  if ! LC_ALL=C awk -v required="$TYPESCRIPT_REQUIRED_MEMBERS" \
    -v v2_required="$TYPESCRIPT_V2_RUST_MEMBERS" '
    BEGIN {
      required_count = split(required, required_names, "|")
      v2_required_count = split(v2_required, v2_required_names, "|")
      for (i = 1; i <= v2_required_count; i++) {
        v2_index[v2_required_names[i]] = i
      }
    }
    {
      name = $0
      if (name == "" || name ~ / link to / || name ~ / -> / \
          || name ~ /^\// || name ~ /\/\// || name ~ /(^|\/)\.\.?(\/|$)/ \
          || name !~ /^[A-Za-z0-9_.+\/-]+$/ || name ~ /\/$/) {
        bad = 1
        next
      }
      if (name in seen) {
        duplicate = 1
        next
      }
      seen[name] = 1
      for (i = 1; i <= required_count; i++) {
        if (name == required_names[i]) {
          counts[i]++
          next
        }
      }
      if (name == "third_party/notices.json") {
        legacy_notice_count++
        next
      }
      if (name == "third_party/notices.md") {
        current_notice_count++
        next
      }
      if (name in v2_index) {
        v2_counts[v2_index[name]]++
        next
      }
      if (name ~ /^third_party\/licenses\/rust\/[A-Za-z0-9_.+-]+(\/[A-Za-z0-9_.+-]+)+$/) {
        non_v2_rust = 1
        next
      }
      unexpected = 1
    }
    END {
      if (bad || duplicate || unexpected) {
        exit 1
      }
      for (i = 1; i <= required_count; i++) {
        if (counts[i] != 1) {
          exit 1
        }
      }
      if (legacy_notice_count == 1 && current_notice_count == 0) {
        exit 0
      }
      if (current_notice_count == 1 && legacy_notice_count == 0 && !non_v2_rust) {
        for (i = 1; i <= v2_required_count; i++) {
          if (v2_counts[i] != 1) {
            exit 1
          }
        }
        exit 0
      }
      exit 1
    }
  ' "$typescript_listing_path"; then
    die "TypeScript collector archive members are unsafe or unexpected"
  fi

  typescript_details_path=$work_dir/typescript-details.txt
  if ! LC_ALL=C tar -tvzf "$typescript_archive_path" \
    >"$typescript_details_path" 2>"$work_dir/typescript-tar-detail.err"; then
    die "cannot read the TypeScript collector archive"
  fi
  if ! LC_ALL=C awk '
    {
      if (substr($0, 1, 1) != "-" || $0 ~ / link to / || $0 ~ / -> /) {
        bad = 1
      }
    }
    END {
      if (bad) {
        exit 1
      }
    }
  ' "$typescript_details_path"; then
    die "TypeScript collector archive contains a non-regular or linked member"
  fi
}

activate_typescript_collector() {
  typescript_previous=
  if [ -e "$typescript_final" ] || [ -L "$typescript_final" ]; then
    [ "$force" -eq 1 ] || die "TypeScript collector family already exists: $typescript_final"
    [ -d "$typescript_final" ] && [ ! -L "$typescript_final" ] \
      || die "TypeScript collector family is not an ordinary directory: $typescript_final"
    typescript_previous=$typescript_stage_dir/previous
    if [ -e "$typescript_previous" ] || [ -L "$typescript_previous" ]; then
      die "TypeScript collector backup target already exists: $typescript_previous"
    fi
    mv "$typescript_final" "$typescript_previous" \
      || die "cannot move the existing TypeScript collector family aside"
  fi
  if [ -e "$typescript_final" ] || [ -L "$typescript_final" ]; then
    die "TypeScript collector destination appeared before activation: $typescript_final"
  fi

  if ! mv "$typescript_candidate" "$typescript_final"; then
    typescript_restore_previous || :
    die "cannot activate the TypeScript collector family at $typescript_final"
  fi

  if [ -n "$typescript_previous" ]; then
    rm -rf "$typescript_previous" 2>/dev/null || :
    if [ -e "$typescript_previous" ] || [ -L "$typescript_previous" ]; then
      return 0
    fi
    typescript_previous=
  fi
  rm -rf "$typescript_stage_dir" 2>/dev/null || :
  if [ ! -d "$typescript_stage_dir" ]; then
    typescript_stage_dir=
  fi
}

stage_typescript_collector() {
  typescript_archive_path=$1
  mkdir -p "$typescript_parent" || die "cannot create the TypeScript collector family directory"
  typescript_stage_dir=$(mktemp -d "$typescript_parent/.valado-typescript.XXXXXX") \
    || die "cannot create a private stage for the TypeScript collector"
  typescript_candidate=$typescript_stage_dir/family
  mkdir "$typescript_candidate" || die "cannot create the staged TypeScript collector family"

  if ! LC_ALL=C tar -xzf "$typescript_archive_path" -C "$typescript_candidate" \
    >/dev/null 2>"$work_dir/typescript-tar-extract.err"; then
    die "cannot extract the TypeScript collector archive"
  fi
  for typescript_member in \
    bin/valado-typescript-collector profile.json build.json LICENSE NOTICE \
    THIRD_PARTY_NOTICES.md; do
    if [ ! -f "$typescript_candidate/$typescript_member" ] || [ -L "$typescript_candidate/$typescript_member" ]; then
      die "TypeScript collector archive is missing a regular $typescript_member"
    fi
  done
  typescript_notice_member=third_party/notices.md
  if [ ! -f "$typescript_candidate/$typescript_notice_member" ] \
    || [ -L "$typescript_candidate/$typescript_notice_member" ]; then
    typescript_notice_member=third_party/notices.json
    if [ ! -f "$typescript_candidate/$typescript_notice_member" ] \
      || [ -L "$typescript_candidate/$typescript_notice_member" ]; then
      die "TypeScript collector archive is missing a regular notice file"
    fi
  fi
  chmod 0755 "$typescript_candidate/$TYPESCRIPT_BINARY_MEMBER" \
    || die "cannot set the executable mode on the staged TypeScript collector"

  activate_typescript_collector
}

install_typescript_collector() {
  typescript_phase=1

  typescript_manifest_path=$work_dir/$TYPESCRIPT_MANIFEST_NAME
  fetch "$REPOSITORY_URL/releases/download/$version/$TYPESCRIPT_MANIFEST_NAME" \
    "$typescript_manifest_path"
  verify_signature "$typescript_manifest_path" "$TYPESCRIPT_SIGNATURE_NAME"

  typescript_digest=$(validate_manifest "$typescript_manifest_path" \
    "$typescript_expected_names" "$typescript_archive_name") || exit 1

  typescript_archive_path=$work_dir/$typescript_archive_name
  fetch "$REPOSITORY_URL/releases/download/$version/$typescript_archive_name" \
    "$typescript_archive_path"
  typescript_actual_digest=$(sha256_file "$typescript_archive_path") || exit 1
  [ "$typescript_actual_digest" = "$typescript_digest" ] \
    || die "SHA-256 checksum mismatch for $typescript_archive_name"

  validate_typescript_archive "$typescript_archive_path"
  stage_typescript_collector "$typescript_archive_path"
}

# ---------------------------------------------------------------------------
# Installer run
# ---------------------------------------------------------------------------

parse_options "$@"
validate_adapter
validate_version
resolve_bin_dir

unset TAR_OPTIONS

require_tools
select_platform
set_archive_names
resolve_typescript_destination

work_dir=
stage_dir=
gpg_home=
typescript_stage_dir=
typescript_previous=
core_installed=0
typescript_phase=0

trap cleanup 0
trap handle_signal 1 2 3 15

work_dir=$(mktemp -d "${TMPDIR:-/tmp}/valado-install.XXXXXX") || die "cannot create a temporary directory"

manifest_path=$work_dir/$MANIFEST_NAME
fetch "$REPOSITORY_URL/releases/download/$version/$MANIFEST_NAME" "$manifest_path"

if [ "$strict_signature" -eq 1 ] || [ "$adapter" = typescript ]; then
  verify_signature "$manifest_path" "$SIGNATURE_NAME"
fi

selected_digest=$(validate_manifest "$manifest_path" "$expected_names" "$archive_name") || exit 1

archive_path=$work_dir/$archive_name
fetch "$REPOSITORY_URL/releases/download/$version/$archive_name" "$archive_path"
actual_digest=$(sha256_file "$archive_path") || exit 1
[ "$actual_digest" = "$selected_digest" ] || die "SHA-256 checksum mismatch for $archive_name"

install_archive "$archive_path"
core_installed=1

if [ "$adapter" = typescript ]; then
  install_typescript_collector
  typescript_phase=0
fi

printf 'Installed valado %s at %s\n' "$version" "$destination"
if [ "$adapter" = typescript ]; then
  printf 'Prepared the TypeScript collector at %s, and valado admits it when a check runs.\n' \
    "$typescript_final"
  printf 'SHA-256 checksums and detached OpenPGP signatures verified for both families against the pinned key in this script.\n'
elif [ "$strict_signature" -eq 1 ]; then
  printf 'SHA-256 checksum and detached OpenPGP signature verified against the pinned key in this script.\n'
else
  printf 'SHA-256 checksum verified, but checksums alone do not authenticate the publisher.\n'
fi

case ":${PATH:-}:" in
  *":$bin_dir:"*) ;;
  *) printf 'Add %s to PATH to run valado.\n' "$bin_dir" ;;
esac

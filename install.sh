#!/bin/sh
set -eu

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

DEFAULT_VERSION="v0.2.0" # x-release-please-version
EXPECTED_PRIMARY_FINGERPRINT="1FB33621EA1E320CB534E4EF0CDE73F1F87D01DB"
EXPECTED_SIGNING_SUBKEY_FINGERPRINT="F9CD055DC254F2154F47AF4FA23DAFF82D91392D"
EXPECTED_PUBLIC_KEY_SHA256="030ce2568ab391b652e61ccc98f1acf6851d3c6df14e59ba219afc58b2bdf48b"
REPOSITORY_URL="https://github.com/soulcodex/valado"
RAW_SOURCE_URL="https://raw.githubusercontent.com/soulcodex/valado"
MANIFEST_NAME="SHA256SUMS"
SIGNATURE_NAME="SHA256SUMS.sig"

# ---------------------------------------------------------------------------
# Diagnostics
# ---------------------------------------------------------------------------

die() {
  printf 'install.sh: %s\n' "$*" >&2
  exit 1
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
  --bin-dir DIR        Directory for the valado binary (default: \$HOME/.local/bin)
  --strict-signature   Verify ${SIGNATURE_NAME} with the pinned release key
  --force              Replace an existing valado binary
  -h, --help           Show this help

The default checks the selected archive against ${MANIFEST_NAME} from the same
release. That detects corruption, but checksums from the same source do not
authenticate the publisher.

--strict-signature fetches the tag-pinned release/public.asc, imports it into
an isolated temporary GnuPG home, verifies the detached signature, and then
verifies the selected archive. The pinned primary key fingerprint is:

  ${EXPECTED_PRIMARY_FINGERPRINT}

This script and that fingerprint are a trust root. They do not authenticate
themselves; compare the fingerprint through an independent channel when that
matters.

Supported hosts: Darwin and Linux on amd64 and arm64. The installer never uses
sudo, edits shell startup files, or writes global caches.
EOF
}

# ---------------------------------------------------------------------------
# Option parsing
# ---------------------------------------------------------------------------

version=$DEFAULT_VERSION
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
    [ -n "${HOME:-}" ] || die "HOME is not set; pass --bin-dir"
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
    die "no SHA-256 tool found; install sha256sum, shasum, or openssl"
  fi

  if [ "$strict_signature" -eq 1 ]; then
    command -v gpg >/dev/null 2>&1 || die "gpg is required for --strict-signature"
  fi
}

# ---------------------------------------------------------------------------
# Temporary state and cleanup
# ---------------------------------------------------------------------------

cleanup() {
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
    die "no SHA-256 tool found; install sha256sum, shasum, or openssl"
  fi
  case $sha256_digest in
    *[!0-9a-f]*) die "SHA-256 tool returned an unexpected digest for $sha256_path" ;;
  esac
  [ "${#sha256_digest}" -eq 64 ] || die "SHA-256 tool returned an unexpected digest for $sha256_path"
  printf '%s\n' "$sha256_digest"
}

validate_manifest() {
  checksum_file=$1
  [ -f "$checksum_file" ] && [ ! -L "$checksum_file" ] \
    || die "checksum manifest is missing or not a regular file"

  checksum_bytes=$(wc -c <"$checksum_file" | tr -d ' ')
  checksum_text_bytes=$(LC_ALL=C tr -d '\000' <"$checksum_file" | wc -c | tr -d ' ')
  [ "$checksum_bytes" -eq "$checksum_text_bytes" ] || die "checksum manifest contains a NUL byte"

  checksum_digest=$(LC_ALL=C awk -F '  ' \
    -v expected_names="$expected_names" \
    -v selected_name="$archive_name" '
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

verify_signature() {
  manifest_path=$1

  public_key_path=$work_dir/public.asc
  signature_path=$work_dir/$SIGNATURE_NAME
  fetch "$RAW_SOURCE_URL/$version/release/public.asc" "$public_key_path"
  fetch "$REPOSITORY_URL/releases/download/$version/$SIGNATURE_NAME" "$signature_path"

  public_key_digest=$(sha256_file "$public_key_path") || exit 1
  [ "$public_key_digest" = "$EXPECTED_PUBLIC_KEY_SHA256" ] \
    || die "release public key does not match the pinned digest"

  gpg_home=$(mktemp -d /tmp/valado-gpg.XXXXXX) || die "cannot create the isolated GnuPG home"
  unset GPG_AGENT_INFO
  GNUPGHOME=$gpg_home
  export GNUPGHOME

  if ! gpg_run --import "$public_key_path" >/dev/null 2>"$work_dir/gpg-import.err"; then
    die "cannot import the release public key"
  fi

  verify_public_key_binding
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
# Installer run
# ---------------------------------------------------------------------------

parse_options "$@"
validate_version
resolve_bin_dir

unset TAR_OPTIONS

require_tools
select_platform
set_archive_names

work_dir=
stage_dir=
gpg_home=

trap cleanup 0
trap 'cleanup; exit 1' 1 2 3 15

work_dir=$(mktemp -d "${TMPDIR:-/tmp}/valado-install.XXXXXX") || die "cannot create a temporary directory"

manifest_path=$work_dir/$MANIFEST_NAME
fetch "$REPOSITORY_URL/releases/download/$version/$MANIFEST_NAME" "$manifest_path"

if [ "$strict_signature" -eq 1 ]; then
  verify_signature "$manifest_path"
fi

selected_digest=$(validate_manifest "$manifest_path") || exit 1

archive_path=$work_dir/$archive_name
fetch "$REPOSITORY_URL/releases/download/$version/$archive_name" "$archive_path"
actual_digest=$(sha256_file "$archive_path") || exit 1
[ "$actual_digest" = "$selected_digest" ] || die "SHA-256 checksum mismatch for $archive_name"

install_archive "$archive_path"

printf 'Installed valado %s at %s\n' "$version" "$destination"
if [ "$strict_signature" -eq 1 ]; then
  printf 'SHA-256 checksum and detached OpenPGP signature verified against the pinned key in this script.\n'
else
  printf 'SHA-256 checksum verified; checksums alone do not authenticate the publisher.\n'
fi

case ":${PATH:-}:" in
  *":$bin_dir:"*) ;;
  *) printf 'Add %s to PATH to run valado.\n' "$bin_dir" ;;
esac

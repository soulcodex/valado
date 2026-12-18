"""Fixtures for installer tests of the optional TypeScript collector family."""

from __future__ import annotations

import re
from pathlib import Path

from release_typescript_notices import RUST_LIBRARY_PATHS
from test_installer_support import (
    INSTALL,
    TARGETS,
    InstallerTestSupport,
    TarEntry,
    make_archive,
)
from test_release_fixtures import PUBLIC_KEY
from test_release_support import file_digest

TYPESCRIPT_PROFILE_ID = "oxc-static-v1"
TYPESCRIPT_STDLIB_DIR = "third_party/licenses/rust/rust-1.100.1"
TYPESCRIPT_V2_RUST_MEMBERS = RUST_LIBRARY_PATHS
TYPESCRIPT_LEGACY_EXTRA_MEMBER = "third_party/licenses/rust/test-package/LICENSE"

FAKE_MV = """\
#!/bin/sh
source_path=
destination_path=
last=
for argument in "$@"; do
  source_path=$last
  last=$argument
done
destination_path=$last
case $source_path in
  */family)
    case $destination_path in
      */oxc-static-v1)
        case ${FAKE_MV_MODE:-} in
          reject-activation | fail-restore) exit 1 ;;
        esac
        ;;
    esac
    ;;
  */previous)
    case $destination_path in
      */oxc-static-v1)
        case ${FAKE_MV_MODE:-} in
          fail-restore) exit 1 ;;
        esac
        ;;
    esac
    ;;
  */oxc-static-v1)
    case $destination_path in
      */previous)
        /bin/mv "$@" || exit $?
        if [ "${FAKE_MV_MODE:-}" = signal-after-aside ]; then
          kill -TERM "$PPID" 2>/dev/null || :
        fi
        exit 0
        ;;
    esac
    ;;
esac
exec /bin/mv "$@"
"""

FAKE_GPG = """\
#!/bin/sh
verify=0
typescript=0
signature=
for argument in "$@"; do
  case $argument in
    --verify) verify=1 ;;
    *TYPESCRIPT_SHA256SUMS.sig) typescript=1; signature=${argument##*/} ;;
    *SHA256SUMS.sig) signature=${argument##*/} ;;
  esac
done
if [ "$verify" -eq 1 ]; then
  [ -z "$signature" ] || printf '%s\\n' "$signature" >>"$FAKE_GPG_LOG"
  if [ "$typescript" -eq 1 ]; then
    while IFS= read -r status_line; do
      printf '%s\\n' "$status_line"
    done <"$FAKE_GPG_TYPESCRIPT_STATUS"
    exit "${FAKE_GPG_TYPESCRIPT_EXIT:-0}"
  fi
  while IFS= read -r status_line; do
    printf '%s\\n' "$status_line"
  done <"$FAKE_GPG_CORE_STATUS"
  exit "${FAKE_GPG_CORE_EXIT:-0}"
fi
exec "$REAL_GPG" "$@"
"""


def install_constant(name: str) -> str:
    match = re.search(rf'^{name}="([^"]+)"', INSTALL.read_text(encoding="utf-8"), re.MULTILINE)
    if match is None:
        raise AssertionError(f"install.sh does not declare {name}")
    return match.group(1)


def typescript_archive_name(version: str, target: str) -> str:
    return f"valado-typescript_{version.removeprefix('v')}_{target}.tar.gz"


def valid_status(subkey: str, primary: str) -> str:
    return (
        "[GNUPG:] NEWSIG\n"
        f"[GNUPG:] KEY_CONSIDERED {primary} 0\n"
        "[GNUPG:] GOODSIG A23DAFF82D91392D Installer Test\n"
        f"[GNUPG:] VALIDSIG {subkey} 2026-11-28 1795899189 0 4 0 22 10 00 {primary}\n"
        "[GNUPG:] TRUST_UNDEFINED 0 pgp\n"
    )


def typescript_binary(version: str, target: str) -> bytes:
    return f"#!/bin/sh\n# valado-typescript-collector {version} {target}\n".encode()


def typescript_profile(version: str, target: str) -> bytes:
    return f'{{"coreVersion":"{version}","target":"{target}"}}\n'.encode()


def typescript_entries(version: str, target: str, *, legacy: bool = False) -> list[TarEntry]:
    if legacy:
        notice = TarEntry("third_party/notices.json", data=b'{"packages":[]}\n')
        extras = [TarEntry(TYPESCRIPT_LEGACY_EXTRA_MEMBER, data=b"supplier license text\n")]
        build = b'{"schema":"valado-typescript-build/v1"}\n'
    else:
        notice = TarEntry("third_party/notices.md", data=b"# generated notices\n")
        extras = [
            TarEntry(path, data=b"rust library copyright\n") for path in TYPESCRIPT_V2_RUST_MEMBERS
        ]
        build = b'{"schema":"valado-typescript-build/v2"}\n'
    return [
        TarEntry("bin/valado-typescript-collector", data=typescript_binary(version, target)),
        TarEntry("profile.json", data=typescript_profile(version, target)),
        TarEntry("build.json", data=build),
        TarEntry("LICENSE", data=b"license\n"),
        TarEntry("NOTICE", data=b"notice\n"),
        TarEntry("THIRD_PARTY_NOTICES.md", data=b"third party notices\n"),
        notice,
        *extras,
    ]


def replace_entry(
    entries: list[TarEntry], name: str, replacement: TarEntry | None
) -> list[TarEntry]:
    result = [entry for entry in entries if entry.name != name]
    if replacement is not None:
        result.append(replacement)
    return result


class TypeScriptInstallerSupport(InstallerTestSupport):
    def setUp(self) -> None:
        super().setUp()
        self.core_status = self.root / "core-status.txt"
        self.typescript_status = self.root / "typescript-status.txt"
        self.gpg_log = self.root / "gpg.log"
        self.core_status.write_text(self.status_text(), encoding="utf-8")
        self.typescript_status.write_text(self.status_text(), encoding="utf-8")
        self.write_executable(self.fake_bin / "gpg", FAKE_GPG)

    def status_text(self) -> str:
        return valid_status(
            install_constant("EXPECTED_SIGNING_SUBKEY_FINGERPRINT"),
            install_constant("EXPECTED_PRIMARY_FINGERPRINT"),
        )

    def environment(self, **overrides: str) -> dict[str, str]:
        environment = super().environment(**overrides)
        if "XDG_DATA_HOME" not in overrides:
            environment["XDG_DATA_HOME"] = ""
        environment.setdefault("FAKE_GPG_CORE_STATUS", str(self.core_status))
        environment.setdefault("FAKE_GPG_TYPESCRIPT_STATUS", str(self.typescript_status))
        environment.setdefault("FAKE_GPG_LOG", str(self.gpg_log))
        return environment

    def make_typescript_release(self, version: str, *, legacy: bool = False) -> None:
        self.make_release(version)
        for target in TARGETS:
            self.write_fixture(
                typescript_archive_name(version, target),
                make_archive(typescript_entries(version, target, legacy=legacy)),
            )
        self.write_typescript_manifest_lines(self.typescript_manifest_lines(version))
        self.write_fixture("SHA256SUMS.sig", b"core signature")
        self.write_fixture("TYPESCRIPT_SHA256SUMS.sig", b"typescript signature")
        self.write_fixture("public.asc", PUBLIC_KEY.read_bytes())

    def typescript_manifest_lines(self, version: str) -> list[str]:
        return [
            f"{file_digest(self.fixtures / typescript_archive_name(version, target))}  "
            f"{typescript_archive_name(version, target)}"
            for target in TARGETS
        ]

    def write_typescript_manifest_lines(self, lines: list[str]) -> None:
        (self.fixtures / "TYPESCRIPT_SHA256SUMS").write_text(
            "\n".join(lines) + "\n", encoding="utf-8"
        )

    def set_typescript_archive(self, version: str, target: str, entries: list[TarEntry]) -> None:
        self.write_fixture(typescript_archive_name(version, target), make_archive(entries))
        self.write_typescript_manifest_lines(self.typescript_manifest_lines(version))

    def family_dir(self, base: Path | None = None) -> Path:
        data_home = base or (self.home / ".local" / "share")
        return data_home / "valado" / "tools" / "typescript" / TYPESCRIPT_PROFILE_ID

    def family_parent(self, base: Path | None = None) -> Path:
        return self.family_dir(base).parent

    def verified_signatures(self) -> list[str]:
        if not self.gpg_log.exists():
            return []
        return self.gpg_log.read_text(encoding="utf-8").splitlines()

    def assert_typescript_absent(self, base: Path | None = None) -> None:
        parent = self.family_parent(base)
        self.assertFalse(self.family_dir(base).exists())
        self.assertEqual(list(parent.glob(".valado-typescript.*")), [])

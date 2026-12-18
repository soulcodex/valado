"""Behavior tests for safe handling of the TypeScript collector archive."""

from __future__ import annotations

from pathlib import Path

from test_install_key_support import require_real_gpg
from test_installer_support import TarEntry
from test_installer_typescript_support import (
    TYPESCRIPT_STDLIB_DIR,
    TypeScriptInstallerSupport,
    replace_entry,
    typescript_entries,
)


class TypeScriptArchiveInstallTests(TypeScriptInstallerSupport):
    def invalid_archive_cases(
        self, base: list[TarEntry], escape: Path
    ) -> dict[str, list[TarEntry]]:
        license_text = f"{TYPESCRIPT_STDLIB_DIR}/licenses/MIT.txt"
        isc_text = f"{TYPESCRIPT_STDLIB_DIR}/licenses/ISC.txt"
        ncsa_text = f"{TYPESCRIPT_STDLIB_DIR}/licenses/NCSA.txt"
        return {
            "missing-notices": [entry for entry in base if entry.name != "third_party/notices.md"],
            "missing-v2-stdlib": [entry for entry in base if entry.name != license_text],
            "unexpected-v2-stdlib-text": [
                *base,
                TarEntry(f"{TYPESCRIPT_STDLIB_DIR}/licenses/Extra.txt", data=b"extra\n"),
            ],
            "wrong-rust-version": [
                *base,
                TarEntry(
                    "third_party/licenses/rust/rust-1.100.0/COPYRIGHT-library.html",
                    data=b"wrong\n",
                ),
            ],
            "mixed-notices": [
                *base,
                TarEntry("third_party/notices.json", data=b'{"packages":[]}\n'),
            ],
            "legacy-crate-in-v2": [
                *base,
                TarEntry("third_party/licenses/rust/test-package/LICENSE", data=b"crate\n"),
            ],
            "unexpected-path": [
                *base,
                TarEntry("third_party/licenses/other/LICENSE", data=b"other"),
            ],
            "traversal": [*base, TarEntry("../escaped-typescript", data=b"evil")],
            "absolute": [*base, TarEntry(str(escape), data=b"evil")],
            "duplicate": [*base, TarEntry("profile.json", data=b"duplicate")],
            "symlink": replace_entry(
                base,
                license_text,
                TarEntry(license_text, kind="symlink", linkname="/etc/passwd"),
            ),
            "hardlink": replace_entry(
                base, isc_text, TarEntry(isc_text, kind="hardlink", linkname="LICENSE")
            ),
            "directory": replace_entry(base, ncsa_text, TarEntry(ncsa_text, kind="directory")),
            "hardlink-suffix": [
                *base,
                TarEntry(f"{TYPESCRIPT_STDLIB_DIR}/LICENSE link to LICENSE", data=b"evil"),
            ],
            "symlink-suffix": [
                *base,
                TarEntry(f"{TYPESCRIPT_STDLIB_DIR}/LICENSE -> LICENSE", data=b"evil"),
            ],
        }

    def test_unsafe_or_incomplete_typescript_archives_are_rejected(self) -> None:
        require_real_gpg()
        version = self.default_version
        base = typescript_entries(version, "darwin_arm64")
        escape = self.root / "escaped-typescript"
        cases = self.invalid_archive_cases(base, escape)
        for index, (name, entries) in enumerate(cases.items()):
            with self.subTest(case=name):
                self.assert_invalid_archive_rejected(version, entries, index, escape)

    def assert_invalid_archive_rejected(
        self, version: str, entries: list[TarEntry], index: int, escape: Path
    ) -> None:
        self.make_typescript_release(version)
        self.set_typescript_archive(version, "darwin_arm64", entries)
        bin_dir = self.root / f"archive-bin-{index}"
        xdg = self.root / f"archive-xdg-{index}"
        family = self.family_dir(xdg)
        family.mkdir(parents=True)
        sentinel = family / "previous-sentinel"
        sentinel.write_text("previous family\n", encoding="utf-8")
        result = self.run_install(
            "--adapter",
            "typescript",
            "--bin-dir",
            str(bin_dir),
            "--force",
            XDG_DATA_HOME=str(xdg),
        )
        self.assert_failed(result)
        self.assertIn("TypeScript collector was not prepared", result.stderr)
        self.assertEqual(
            self.destination(bin_dir).read_bytes(),
            f"binary:{version}:darwin_arm64\n".encode(),
        )
        self.assertFalse(escape.exists())
        self.assertEqual(sentinel.read_text(encoding="utf-8"), "previous family\n")
        self.assertFalse((family / "bin" / "valado-typescript-collector").exists())
        self.assertEqual(list(family.parent.glob(".valado-typescript.*")), [])

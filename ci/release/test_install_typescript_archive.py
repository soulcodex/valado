"""Behavior tests for safe handling of the TypeScript collector archive."""

from __future__ import annotations

from pathlib import Path

from test_install_key_support import require_real_gpg
from test_installer_support import TarEntry
from test_installer_typescript_support import (
    TypeScriptInstallerSupport,
    replace_entry,
    typescript_entries,
)


class TypeScriptArchiveInstallTests(TypeScriptInstallerSupport):
    def invalid_archive_cases(
        self, base: list[TarEntry], escape: Path
    ) -> dict[str, list[TarEntry]]:
        collector = "bin/valado-typescript-collector"
        profile = "profile.json"
        extra = TarEntry("third_party/archive-notes.txt", data=b"safe archive data\n")
        return {
            "missing-collector": replace_entry(base, collector, None),
            "missing-profile": replace_entry(base, profile, None),
            "traversal": [*base, TarEntry("../escaped-typescript", data=b"evil")],
            "absolute": [*base, TarEntry(str(escape), data=b"evil")],
            "duplicate-profile": [*base, TarEntry(profile, data=b"duplicate")],
            "duplicate-extra": [*base, extra, TarEntry(extra.name, data=b"duplicate")],
            "symlink-profile": replace_entry(
                base, profile, TarEntry(profile, kind="symlink", linkname="/etc/passwd")
            ),
            "symlink-collector": replace_entry(
                base,
                collector,
                TarEntry(collector, kind="symlink", linkname="/etc/passwd"),
            ),
            "hardlink-profile": replace_entry(
                base, profile, TarEntry(profile, kind="hardlink", linkname=collector)
            ),
            "directory-profile": replace_entry(base, profile, TarEntry(profile, kind="directory")),
            "hardlink-suffix": [
                *base,
                TarEntry("extras/member link to profile.json", data=b"evil"),
            ],
            "symlink-suffix": [
                *base,
                TarEntry("extras/member -> profile.json", data=b"evil"),
            ],
            "ancillary-symlink": [
                *base,
                TarEntry("extras/link", kind="symlink", linkname="/etc/passwd"),
            ],
            "ancillary-hardlink": [
                *base,
                TarEntry("extras/link", kind="hardlink", linkname=profile),
            ],
            "ancillary-directory": [
                *base,
                TarEntry("extras/directory", kind="directory"),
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
        self.assertEqual(sorted(path.name for path in family.iterdir()), ["previous-sentinel"])
        self.assertEqual(list(family.parent.glob(".valado-typescript.*")), [])

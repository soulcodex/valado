"""Behavior tests for safe handling of the TypeScript collector archive."""

from __future__ import annotations

from test_install_key_support import require_real_gpg
from test_installer_support import TarEntry
from test_installer_typescript_support import TypeScriptInstallerSupport, typescript_entries


class TypeScriptArchiveInstallTests(TypeScriptInstallerSupport):
    def test_unsafe_or_incomplete_typescript_archives_are_rejected(self) -> None:
        require_real_gpg()
        version = self.default_version
        base = typescript_entries(version, "darwin_arm64")
        escape = self.root / "escaped-typescript"
        cases = {
            "missing-notices": [
                entry for entry in base if entry.name != "third_party/notices.json"
            ],
            "unexpected-path": [
                *base,
                TarEntry("third_party/licenses/other/LICENSE", data=b"other"),
            ],
            "traversal": [*base, TarEntry("../escaped-typescript", data=b"evil")],
            "absolute": [*base, TarEntry(str(escape), data=b"evil")],
            "duplicate": [*base, TarEntry("profile.json", data=b"duplicate")],
            "symlink": [
                *base,
                TarEntry(
                    "third_party/licenses/rust/test-package/link",
                    kind="symlink",
                    linkname="/etc/passwd",
                ),
            ],
            "hardlink": [
                *base,
                TarEntry(
                    "third_party/licenses/rust/test-package/hard",
                    kind="hardlink",
                    linkname="LICENSE",
                ),
            ],
            "directory": [
                *base,
                TarEntry("third_party/licenses/rust/test-package/dir", kind="directory"),
            ],
            "hardlink-suffix": [
                *base,
                TarEntry(
                    "third_party/licenses/rust/test-package/LICENSE link to LICENSE",
                    data=b"evil",
                ),
            ],
            "symlink-suffix": [
                *base,
                TarEntry(
                    "third_party/licenses/rust/test-package/LICENSE -> LICENSE",
                    data=b"evil",
                ),
            ],
        }
        for index, (name, entries) in enumerate(cases.items()):
            with self.subTest(case=name):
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

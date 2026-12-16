"""Behavior tests for published releases carrying both signed families."""

from __future__ import annotations

import subprocess

from test_release_fixtures import RELEASE_ID, REPO, SHA, TAG
from test_release_support import ReleaseVerificationTest, asset, release
from test_release_typescript_support import write_family


class TypeScriptPublishedTests(ReleaseVerificationTest):
    def setUp(self) -> None:
        super().setUp()
        self.core = self.make_bundle()
        self.typescript = write_family(self.root / "typescript", SHA)
        (self.typescript / "TYPESCRIPT_SHA256SUMS.sig").write_bytes(b"fixture")

    def assets(self) -> list[dict[str, object]]:
        digests = {**self.bundle_digests(self.core), **self.bundle_digests(self.typescript)}
        return [asset(name, digests[name]) for name in sorted(digests)]

    def run_published(self, assets: list[dict[str, object]]) -> subprocess.CompletedProcess[str]:
        self.set_responses(
            {
                f"repos/{REPO}/releases?per_page=100": [
                    [release(RELEASE_ID, TAG, False, SHA, immutable=True)]
                ],
                f"repos/{REPO}/releases/{RELEASE_ID}": release(
                    RELEASE_ID, TAG, False, SHA, immutable=True
                ),
                f"repos/{REPO}/releases/{RELEASE_ID}/assets?per_page=100": [assets],
                f"repos/{REPO}/git/ref/tags/{TAG}": {"object": {"type": "commit", "sha": SHA}},
            }
        )
        return self.run_verify(
            "published",
            "--bundle",
            str(self.core),
            "--typescript-family",
            str(self.typescript),
            "--tag",
            TAG,
            "--sha",
            SHA,
            "--release-id",
            str(RELEASE_ID),
        )

    def test_published_accepts_complete_twelve_assets(self) -> None:
        result = self.run_published(self.assets())
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_published_rejects_missing_asset(self) -> None:
        assets = self.assets()
        assets.pop()
        result = self.run_published(assets)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing expected assets", result.stderr)

    def test_published_rejects_extra_asset(self) -> None:
        assets = self.assets()
        assets.append(asset("extra.tar.gz", "d" * 64))
        result = self.run_published(assets)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("unexpected asset", result.stderr)

    def test_published_rejects_duplicate_asset(self) -> None:
        assets = self.assets()
        assets.append(assets[0])
        result = self.run_published(assets)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("duplicate asset", result.stderr)

    def test_published_rejects_tampered_asset(self) -> None:
        assets = self.assets()
        name = assets[0]["name"]
        assets[0] = asset(str(name), "d" * 64)
        result = self.run_published(assets)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("does not match the retained bundle", result.stderr)

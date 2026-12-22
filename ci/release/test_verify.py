#!/usr/bin/env python3
"""Run release verifier behavior tests."""

from __future__ import annotations

import sys
import unittest

from test_homebrew_pr import HomebrewPullRequestTests
from test_homebrew_release import HomebrewReleaseTests
from test_homebrew_tap import HomebrewTapTests
from test_homebrew_typescript import HomebrewTypeScriptTapTests
from test_install_failure import InstallTests
from test_install_gpg_status import GpgStatusInstallTests
from test_install_platform import InstallPlatformTests
from test_install_signature import SignatureInstallTests
from test_install_tools import InstallToolTests
from test_install_typescript_acquisition import TypeScriptAcquisitionInstallTests
from test_install_typescript_archive import TypeScriptArchiveInstallTests
from test_install_typescript_preservation import TypeScriptPreservationInstallTests
from test_install_typescript_selection import TypeScriptSelectionInstallTests
from test_release_artifact import RealArtifactTests
from test_release_bundle import BundleTests, SnapshotTests
from test_release_cohort import CohortTests
from test_release_draft import DraftTests
from test_release_published import PublishedTests
from test_release_signing_key import SigningKeyTests
from test_release_typescript_family import TypeScriptFamilyTests
from test_release_typescript_manifest import TypeScriptManifestTests
from test_release_typescript_package import TypeScriptPackageTests
from test_release_typescript_published import TypeScriptPublishedTests
from test_release_uploaded import UploadedTests
from test_stage_go_texts import StageGoTextsTests

TEST_CASES = (
    BundleTests,
    StageGoTextsTests,
    SnapshotTests,
    CohortTests,
    RealArtifactTests,
    TypeScriptFamilyTests,
    TypeScriptManifestTests,
    TypeScriptPackageTests,
    SigningKeyTests,
    InstallPlatformTests,
    InstallTests,
    InstallToolTests,
    GpgStatusInstallTests,
    TypeScriptSelectionInstallTests,
    TypeScriptAcquisitionInstallTests,
    TypeScriptArchiveInstallTests,
    TypeScriptPreservationInstallTests,
    SignatureInstallTests,
    HomebrewPullRequestTests,
    HomebrewReleaseTests,
    HomebrewTypeScriptTapTests,
    HomebrewTapTests,
    TypeScriptPublishedTests,
    DraftTests,
    UploadedTests,
    PublishedTests,
)


def build_suite() -> unittest.TestSuite:
    loader = unittest.defaultTestLoader
    suite = unittest.TestSuite()
    for test_case in TEST_CASES:
        suite.addTests(loader.loadTestsFromTestCase(test_case))
    return suite


def main() -> int:
    result = unittest.TextTestRunner(verbosity=1).run(build_suite())
    return 0 if result.wasSuccessful() else 1


if __name__ == "__main__":
    sys.exit(main())

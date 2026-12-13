#!/usr/bin/env python3
"""Run release verifier behavior tests."""

from __future__ import annotations

import sys
import unittest

from test_homebrew_release import HomebrewReleaseTests
from test_homebrew_tap import HomebrewTapTests
from test_install_failure import InstallTests
from test_install_gpg_status import GpgStatusInstallTests
from test_install_native_acquisition import NativeAcquisitionInstallTests
from test_install_native_archive import NativeArchiveInstallTests
from test_install_native_preservation import NativePreservationInstallTests
from test_install_native_selection import NativeSelectionInstallTests
from test_install_platform import InstallPlatformTests
from test_install_signature import SignatureInstallTests
from test_install_tools import InstallToolTests
from test_release_artifact import RealArtifactTests
from test_release_bundle import BundleTests, SnapshotTests
from test_release_cohort import CohortTests
from test_release_draft import DraftTests
from test_release_native_family import NativeFamilyTests
from test_release_native_manifest import NativeManifestTests
from test_release_native_package import NativePackageTests
from test_release_published import PublishedTests
from test_release_signing_key import SigningKeyTests
from test_release_uploaded import UploadedTests
from test_stage_go_texts import StageGoTextsTests

TEST_CASES = (
    BundleTests,
    StageGoTextsTests,
    SnapshotTests,
    CohortTests,
    RealArtifactTests,
    NativeFamilyTests,
    NativeManifestTests,
    NativePackageTests,
    SigningKeyTests,
    InstallPlatformTests,
    InstallTests,
    InstallToolTests,
    GpgStatusInstallTests,
    NativeSelectionInstallTests,
    NativeAcquisitionInstallTests,
    NativeArchiveInstallTests,
    NativePreservationInstallTests,
    SignatureInstallTests,
    HomebrewReleaseTests,
    HomebrewTapTests,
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

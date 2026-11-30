#!/usr/bin/env python3
"""Run release verifier behavior tests."""

from __future__ import annotations

import sys
import unittest

from test_homebrew_release import HomebrewReleaseTests
from test_homebrew_tap import HomebrewTapTests
from test_install_failure import InstallTests
from test_install_platform import InstallPlatformTests
from test_install_signature import SignatureInstallTests
from test_release_bundle import BundleTests, SnapshotTests
from test_release_draft import DraftTests
from test_release_published import PublishedTests
from test_release_signing_key import SigningKeyTests
from test_release_uploaded import UploadedTests

TEST_CASES = (
    BundleTests,
    SnapshotTests,
    SigningKeyTests,
    InstallPlatformTests,
    InstallTests,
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

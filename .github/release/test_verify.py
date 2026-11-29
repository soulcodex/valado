#!/usr/bin/env python3
"""Run release verifier behavior tests."""

from __future__ import annotations

import sys
import unittest

from verify_test_bundle import BundleTests, SnapshotTests
from verify_test_draft import DraftTests
from verify_test_install import InstallTests, SignatureInstallTests
from verify_test_published import PublishedTests
from verify_test_signing_key import SigningKeyTests
from verify_test_uploaded import UploadedTests

TEST_CASES = (
    BundleTests,
    SnapshotTests,
    SigningKeyTests,
    InstallTests,
    SignatureInstallTests,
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

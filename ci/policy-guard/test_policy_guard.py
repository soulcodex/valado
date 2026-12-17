#!/usr/bin/env python3
"""Run Valado policy guard Action behavior tests."""

from __future__ import annotations

import sys
import unittest

from test_guard import GuardDriverBoundaryTests
from test_guard_binding import GuardDriverBindingTests
from test_guard_inputs import GuardDriverInputTests
from test_guard_live import GuardDriverLiveTests

TEST_CASES = (
    GuardDriverBoundaryTests,
    GuardDriverBindingTests,
    GuardDriverInputTests,
    GuardDriverLiveTests,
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

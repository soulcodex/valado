# Native collector test value

Tests MUST protect distinct observable behavior or a credible regression at the smallest owning
boundary. Improve or remove shape-only, helper-choreography and duplicate tests. No production
seams or test exports solely for coverage. A useful test does not need an explanatory comment.

For each new or materially changed test, identify the behavior or safety invariant its assertions
protect and the realistic regression that should make it fail. Keep the test only when that
protection is worth its maintenance. Use independently expected outcomes, not expectations derived
from the same collector logic being tested. Controlled mutations are selective evidence, not a
mandatory per-test receipt or a new automation framework.

Apply the [code-quality gates](QUALITY.md) to tests and helpers too. Before executing Cargo tests,
load the [build and execution guidance](BUILD.md). Review useful behavior protection separately
from line counts, formatting and lint results.

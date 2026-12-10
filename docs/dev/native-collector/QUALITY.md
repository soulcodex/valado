# Native collector code quality

These gates apply to all authored Rust source, tests and test helpers in the private collector.

## File size and responsibility

Every authored `.rs` file MUST have at most 300 physical lines, including blank lines and comments.
Exclude build outputs under `target/` and third-party Cargo-home sources, not tracked code labelled
as generated. Include untracked new Rust files in the direct line-count check before handoff.
Do not minify code or move arbitrary fragments into extra modules just to pass the count.

Modules and functions MUST have one cohesive responsibility and one clear reason to change.
Separate protocol/input validation, filesystem observation, source discovery, AST extraction,
resolution and output when they own different decisions. Do not scatter one decision among
forwarding helpers, generic registries, callback pipelines or interfaces with no real consumer.

Run the direct file cap from `tools/typescript-collector`, including new untracked source:

```sh
git ls-files -z --cached --others --exclude-standard -- '*.rs' | xargs -0 awk 'FNR == 301 { print FILENAME " exceeds 300 physical lines"; failed = 1 } END { exit failed }'
```

Git discovery is NUL-safe. Awk counts blank/comment lines and an unterminated final line. This is a
physical-file check, not Clippy's function-body measurement. Real build output stays ignored, while
tracked authored code is not exempt merely because it is labelled generated.

## Function size and control flow

The crate's `Cargo.toml` enables `too_many_lines` and `excessive_nesting`. `clippy.toml` sets the
nesting threshold to 5. The required all-target Clippy command denies warnings, enforcing both
signals. `too_many_lines` uses the pinned tool's default 100 function body-code lines, excluding
blanks/comments and some closure/macro expansions. It does not replace the physical 300 file cap.

Review actual control-flow and cyclomatic complexity independently. Pinned Clippy does not provide
a true cyclomatic metric, and its cognitive heuristic is not used as one. Passing lint thresholds
is not proof that a routine has one responsibility. Separate independently changing decisions such
as Oxc frontend evidence, resolution, ownership-state invariants and fact assembly when that makes
the boundary clearer. Do not extract an arbitrary tail, forwarding helper or stateful framework
merely to reduce a score. A cohesive routine close to a threshold requires deliberate review before
growth, not automatic fragmentation.

## Rust and readability

Use idiomatic Rust with explicit ownership/borrowing, typed closed variants, exhaustive matches
and useful errors. Prefer direct dependencies and control flow. Do not clone to hide an ownership
mistake or introduce traits, fallbacks and compatibility layers without a current need.

Names, types and direct control flow MUST explain the code. Remove mechanical comments, section
labels, constant descriptions, fixture narration and redundant rustdoc. A comment is exceptional:
it must preserve an indispensable safety invariant or externally owned constraint that clearer
code cannot express. Keep required tool directives or externally required API documentation.
Do not add a missing-docs lint that manufactures boilerplate in this private crate.

Passing formatting, lints or line counts does not establish SoC or SRP. Reviewers MUST assess real
ownership and execution paths as separate acceptance gates. File splitting must follow
responsibility.

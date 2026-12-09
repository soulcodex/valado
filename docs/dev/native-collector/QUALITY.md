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

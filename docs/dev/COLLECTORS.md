# TypeScript collector

The `collectors/typescript` crate produces static facts through public Oxc parser,
semantic and resolver APIs. Go owns policy, canonical verification and result shaping. Public
Oxc/vendor types stay inside the facts boundary. The [TypeScript support
contract](../adapters/TYPESCRIPT.md) defines installed checking. This guide owns contributor
build, quality and test containment. CI coverage is in [CI and release](CI_AND_RELEASE.md).

Supported users acquire prebuilt collector families. Rust, Cargo, Node and Oxc setup or
compilation are never required for installation or checking. Ordinary Go work needs no Rust.

## Build and execution

Collector preparation and builds require current work authority and an inspected dependency and
build surface. Cargo build scripts and proc macros execute dependency code. Lock, metadata or fetch
evidence neither admits them nor proves executable behavior. Use the approved environment and owned
Cargo-home, target and temporary paths. Do not execute subject scripts, config, plugins, hooks,
builds or dependency installation.

Use the pinned toolchain `1.100.1` with rustfmt and Clippy, and the locked dependencies. Separate
network-enabled dependency preparation from admitted offline builds. Cargo offline mode constrains
Cargo acquisition, not arbitrary process networking or filesystem access. Do not change toolchain
pins, suppress warnings or add host-tool workarounds to obtain a passing result.

Run from `collectors/typescript` with `RUSTUP_AUTO_INSTALL=0` and owned paths:

```sh
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo fmt --all -- --check
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo check --locked --offline --all-targets
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo clippy --locked --offline --all-targets -- -D warnings
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo test --locked --offline --all-targets
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo build --locked --offline --release --target-dir target
```

Report exact commands, outcomes and actual warnings. Build or test authority does not imply
installation, integration, publication or release authority.

## Prepared product checks

Build the pinned collector and an ordinary core first, then pass those exact prepared paths to the
opt-in `integration` suite. The core inherits the development identity from an ordinary build
without a release stamp, so the prepared profile binds `coreVersion` `dev`:

```sh
(cd collectors/typescript && RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 \
  cargo build --locked --offline --release --target-dir target)
go build -buildvcs=false -mod=readonly -o "$PWD/collectors/typescript/target/valado" ./cmd/valado
go test -tags integration -count=1 ./test/integration/typescript/ -args \
  -valado-core "$PWD/collectors/typescript/target/valado" \
  -valado-collector "$PWD/collectors/typescript/target/release/valado-typescript-collector" \
  -valado-lock "$PWD/collectors/typescript/Cargo.lock" \
  -valado-source "$PWD"
```

The suite builds nothing, requires every argument, creates only owned temporary family metadata and
never runs an older local or installed fallback. Rebuild prepared inputs after changes before using
their evidence. There is no source-scanning freshness service or check-time compilation, and default
Go commands do not inspect collector inputs. Local collector evidence is host-scoped, not
release-target or installation qualification. Host tool setup is in
[local quality setup](LOCAL_QUALITY_SETUP.md). It does not prepare Rust.

## Shared mechanics

Concrete external-collector mechanics are shared from
[`internal/adapters/analysis/collector`](../../internal/adapters/analysis/collector/): child process
lifecycle and bounds, held contained-root access and neutral directory entries, subject-root
overlap, trusted-directory and actual-file digest checks, and strict exact-object JSON admission.
The [adapter ownership guide](../adapters/ARCHITECTURE.md#shared-collector-mechanics) maps each API
to what the TypeScript adapter still owns. TypeScript retains its profile/family admission,
collector request, frame order, field and record semantics, source freshness rechecks, observation
policy and canonical mapping. It translates neutral `DirectoryEntry` values to its private
`collectorEntry`.

A future external adapter implements the existing `port.Adapter`, composes only the concrete
mechanics it needs with explicit process inputs and caller contexts, and keeps language policy and
mapping local. Do not add a registry, base adapter, plugin interface, universal protocol or language
switch. `NewInstalled` preserves constructor timing with an explicit background context only at its
own synchronous admission boundary. Add evidence in the shared package for shared contracts and in
the language adapter for language policy.

## Quality

Every authored `.rs` file MUST have at most 300 physical lines, including blank and comment lines.
Exclude build outputs under `target/` and third-party Cargo-home sources, not tracked code labelled
as generated. Include untracked new Rust files in the check before handoff. Do not minify code or
move arbitrary fragments into extra modules to pass the count.

Run the direct cap from `collectors/typescript`:

```sh
find . -path './target' -prune -o -type f -name '*.rs' \
  -exec awk 'FNR == 301 { print FILENAME " exceeds 300 physical lines"; failed = 1 } END { exit failed }' {} +
```

Discovery is NUL-safe through `find -exec ... {} +` and does not consult Git metadata or ambient
ignore state. It walks the collector root, includes nested and new authored Rust, and prunes only
the actual `target/` build output. Non-zero `find` or `awk` failure is not masked by a pipeline.
Awk counts blank and comment lines and an unterminated final line. This is a physical-file check,
not Clippy's function-body measurement. Cargo-home sources stay outside this collector root.

Modules and functions MUST have one cohesive responsibility and one clear reason to change.
Separate protocol/input validation, filesystem observation, source discovery, AST extraction,
resolution and output when they own different decisions. Do not scatter one decision among
forwarding helpers, generic registries, callback pipelines or interfaces with no real consumer.

The crate enables `too_many_lines` and `excessive_nesting`. `clippy.toml` sets the nesting threshold
to 5, and the all-target Clippy command denies warnings. `too_many_lines` uses the pinned default
100 function body-code lines, excluding blanks, comments and some expansions. It does not replace
the physical cap. Pinned Clippy has no true cyclomatic metric. Review actual control flow and
responsibility independently, and do not extract an arbitrary tail or stateful framework to reduce
a score.

Use idiomatic Rust with explicit ownership and borrowing, typed closed variants, exhaustive matches
and useful errors. Prefer direct dependencies and control flow. Do not clone to hide an ownership
mistake, or add traits, fallbacks and compatibility layers without a current need. Names, types and
direct flow explain the code. A comment is exceptional: it preserves an indispensable safety
invariant or externally owned constraint that clearer code cannot express. Keep required tool
directives and externally required API documentation. Do not add a missing-docs lint to this
private crate.

Passing formatting, lints or line counts does not establish separation of concerns or single
responsibility. Reviewers MUST assess real ownership and execution paths as separate acceptance
gates, and file splitting must follow responsibility.

## Testing

Tests MUST protect distinct observable behavior or a credible regression at the smallest owning
boundary. Improve or remove shape-only, helper-choreography and duplicate tests. Do not add
production seams or test exports solely for coverage. A useful test does not need an explanatory
comment.

For each new or materially changed test, identify the behavior or safety invariant its assertions
protect and the realistic regression that should make it fail. Keep it only when that protection is
worth its maintenance. Use independently expected outcomes, not expectations derived from the same
collector logic being tested. Controlled mutations are selective evidence, not a mandatory per-test
receipt or a new automation framework.

Apply the [quality gates](#quality) to tests and helpers, and load [build and
execution](#build-and-execution) before running Cargo tests. Review useful behavior protection
separately from line counts, formatting and lint results.

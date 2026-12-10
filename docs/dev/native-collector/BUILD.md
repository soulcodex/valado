# Native collector build and execution

Native preparation and builds require current work authority and an inspected dependency/build
surface. Cargo build scripts and proc macros execute dependency code. Lock/metadata/fetch evidence
alone does not admit them or prove executable behavior. Use the approved environment and owned
Cargo-home, target and temporary paths. Do not execute subject scripts, config, plugins, hooks,
builds or dependency installation.

Use the pinned toolchain and locked dependencies. Separate network-enabled dependency preparation
from admitted offline builds. Cargo offline mode constrains Cargo acquisition, not arbitrary
process networking or filesystem access. Do not change toolchain pins, suppress warnings or add
host-tool workarounds just to obtain a passing result.

Run native commands from `tools/typescript-collector` with the admitted Cargo home, owned target and
temporary directory, scrubbed environment and `RUSTUP_AUTO_INSTALL=0`. The pinned Rust toolchain is
`1.100.1`, including rustfmt and Clippy. Prepare trusted dependencies separately before offline
checking. The direct commands are:

```sh
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo fmt --all -- --check
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo check --locked --offline --all-targets
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo clippy --locked --offline --all-targets -- -D warnings
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo test --locked --offline --all-targets
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo build --locked --offline --release --target-dir target
```

Also run the [physical-file cap and independent quality review](QUALITY.md). Report exact commands,
outcomes and actual warnings. The function-size and nesting lints are additional signals, not
cyclomatic measurements or proof of ownership and useful tests. Do not claim a CI job or remote
event ran from local checks or workflow metadata alone.

Build or test authority does not imply installation, integration, publication or release authority.
Ordinary local Go builds and checks must not acquire a Rust requirement. Supported users acquire
prebuilt components without Rust, Cargo, Node or Oxc setup or compilation during
installation/checking.

## Checkout-built product checks

The contributor route is separate from installed Homebrew/XDG profiles. From the repository root,
build the core variant and run the opt-in suite against the explicit absolute trusted checkout:

```sh
go build -tags valado_dev -o tools/typescript-collector/target/valado-dev ./cmd/valado
VALADO_DEVELOPMENT_CHECKOUT="$PWD" go test -tags valado_dev -count=1 ./test/integration/typescript/
```

Prepare the pinned native dependencies before this suite. Its helper rebuilds the exact fixed
collector and core outputs before product invocations, and stops on preparation failure. It never
runs an older local or installed fallback. Manual use of the checkout-built CLI likewise requires
rebuilding after changes. There is no source-scanning freshness service or check-time compilation.

Only tagged contributor composition reads `VALADO_DEVELOPMENT_CHECKOUT`. Ordinary installed
binaries contain no lookup of that variable, and default Go commands do not inspect native inputs.
The development route is not an installed TypeScript hook-enrollment or runtime executable override.
Local native evidence is host-scoped, not release-target or installation qualification.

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

Before handoff, check every authored Rust file against the hard line cap and run the admitted pinned
rustfmt, check, Clippy, tests and required build recipe. Report exact commands, outcomes and actual
warnings. Passing these checks does not prove SoC, SRP or useful tests. Do not claim that a native
CI job exists before its owning integration is implemented.

Build or test authority does not imply installation, integration, publication or release authority.
Go-only work must not acquire a Rust requirement. Ordinary supported users acquire prebuilt
components without Rust, Cargo, Node or Oxc setup or compilation during installation/checking.

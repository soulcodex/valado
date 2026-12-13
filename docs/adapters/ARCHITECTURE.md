# Adapter ownership

Read this boundary before changing language selection, source facts or a collector integration.
The [core architecture](../dev/ARCHITECTURE.md) owns the CLI's dependency direction and public
use cases. The [TypeScript guide](TYPESCRIPT.md) owns supported source scope, not a second policy.

## Facts flow inward

`cmd/di` constructs one selected adapter for an invocation. Cobra converts `--adapter` and
`--project` into application-owned values. Selection does not live in policy YAML, come from
subject scripts or vary per file. Diff uses the same selection independently on each root.

An adapter translates source/tool evidence into the existing typed analysis records. Go's
canonical framing and verifier admit that stream before the existing policy, applicability,
finding identity and result consumers rely on it. Raw parser, resolver and private wire types
stay inside the adapter. Missing facts cannot be replaced with invented units, edges or counts.

| Owner | Responsibility |
| --- | --- |
| Domain | Declared architectural permissions, typed analysis/policy values and pure decisions |
| Application | Complete checking/config/diff/explain/guard operations and consumed ports |
| Native Go adapter | In-process direct imports in the selected native Go build context |
| Private TypeScript producer | Supported static source/dependency/context/input facts through public Oxc APIs |
| Go TypeScript adapter | Exact tool admission, bounded child lifecycle, strict private evidence validation, input rechecks and canonical mapping |
| CLI/JSON/text adapters | Argument/result translation and safe published exits/output |
| Consumer/VCS | Trusted invocation, policy approval, current validation, protected controls and bypass rules |

## Private TypeScript component

The private Rust crate is `collectors/typescript`. Its fixed semantic identity is
`oxc-static-v1`, private protocol `valado-typescript-facts/v1` and Go adapter `typescript/v1`.
Package/release versions are separate identities. Public Oxc owns parsing, semantic bindings and
module/config resolution. The crate does not evaluate policy or reproduce the Go canonical stream.
It is not a custom TypeScript compiler, executable plugin or runtime dependency oracle.

Go admits a complete bounded request/response from one child per selected analysis. Actual source
and input identities, target membership, occurrences and locations must remain consistent through
completion. Caller cancellation and failures terminate/reap the child. No raw stderr/host paths,
retry, alternative collector or partial successful terminal escapes the boundary.

Installed construction selects one Homebrew or XDG family from the trusted core installation
context. Its profile and actual executable bind exact compatible protocol/profile/core/build/lock/
host identities. Family/profile/executable paths cannot be supplied by an original or actual
subject root, including symlink-resolved identities. Guard and hook construction therefore carry
the original repository root even when collector analysis sees temporary snapshots. Checking never
searches a subject/PATH tool, downloads, repairs or builds a missing component.

The development-identity ordinary core uses the same family selection and admits only the exact
`dev` profile for that identity. The opt-in integration suite instead receives explicit prepared
core, collector, lock and source paths and builds nothing. Its freshness contract is
rebuild-before-use, not source scanning or installed fallback. Go-only work needs no collector
toolchain. See [collector preparation](../dev/COLLECTORS.md#build-and-execution) and
[quality ownership](../dev/COLLECTORS.md#quality).

## Workflow evidence and authority

Guard context is a closed language-specific value. Stable collector compatibility and normalized
projects must match. Baseline/candidate configuration, required-source and resolution-input digests
record each actual snapshot and can change during ordinary source work. Reached-control inspection
reuses those same completed analyses and both snapshots' union. It does not run another collector
or keep a global discovery cache.

Go hook receipts preserve v1 bytes and meaning. Explicit TypeScript enrollment creates a v2 receipt
with installed compatibility, and replay uses only its validated selection. The contributor route
cannot enroll/replay installed TypeScript hooks. Read the [hook contract](../dev/LOCAL_HOOKS.md)
and [guard contract](../dev/POLICY_GUARD.md) before changing these boundaries.

The [Action](../dev/GITHUB_ACTION.md) is a thin trusted caller, not another policy or approval
engine. A technically ready policy/control proposal still requires independent owner approval.
Subject files are data, and a static pass is not proof of every runtime dependency or an operating-
system sandbox. Do not repair a mismatch by weakening policy, changing scope or silently advancing
an approved baseline.

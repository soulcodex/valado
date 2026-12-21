# Adapter ownership

Read this boundary before changing language selection, source facts or a collector integration.
The [core architecture](../dev/ARCHITECTURE.md) owns the CLI's dependency direction and public
use cases. The [TypeScript guide](TYPESCRIPT.md) owns supported source scope, not a second policy.

## Facts flow inward

`cmd/di` constructs one selected adapter for an invocation, using the
[adapter selection rules](README.md#select-an-adapter). Selection does not live in policy YAML,
come from subject scripts or vary per file.

Adapters translate source and tool evidence into the existing typed analysis records. Go's
canonical framing and verifier admit that stream before the existing policy, applicability,
finding identity and result consumers rely on it. Raw parser, resolver and private wire types
stay inside the adapter. Missing facts cannot be replaced with invented units, edges or counts.

| Owner | Responsibility |
| --- | --- |
| Domain | Declared architectural permissions, typed analysis/policy values and pure decisions |
| Application | Complete checking/config/diff/explain/guard operations and consumed ports |
| Native Go adapter | In-process direct imports in the selected native Go build context |
| Private TypeScript producer | Supported static source/dependency/context/input facts through public Oxc APIs |
| Go TypeScript adapter | TypeScript family/profile admission, local request/protocol/wire semantics, strict private evidence validation, input rechecks, observation policy and canonical mapping through shared mechanics |
| Shared collector mechanics | Concrete child lifecycle, contained root observation, subject-root overlap, artifact digest and strict JSON object checks in `internal/adapters/analysis/collector` |
| CLI/JSON/text adapters | Argument/result translation and safe published exits/output |
| Consumer/VCS | Trusted invocation, policy approval, current validation, protected controls and bypass rules |

## Private TypeScript component

The private Rust crate is `collectors/typescript`. Its stable profile kind is `oxc-static`, private
wire protocol `valado-typescript-facts/v1` and Go adapter `typescript/v1`. Released core and
collector builds must belong to the same existing release cohort. The profile kind does not carry
another version counter, and wire compatibility remains independently versioned. Public Oxc owns
parsing, semantic bindings and module/config resolution. A narrow structural loader recognizes
supported top-level Vue single-file-component block envelopes and script attributes while leaving
JavaScript/TypeScript parsing, bindings and resolution to Oxc. The crate does not evaluate policy or
reproduce the Go canonical stream. It is not a custom TypeScript compiler, cross-block binder,
framework compiler, template or style processor, executable plugin or runtime dependency oracle.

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

## Shared collector mechanics

Concrete external-collector mechanics live once in
[`internal/adapters/analysis/collector`](../../internal/adapters/analysis/collector/). Language
adapters compose them and keep their own supported scope, identities, profile/family admission,
request and wire semantics, freshness policy and mapping into domain records.

| Shared API | Owns | Stays with the language adapter |
| --- | --- | --- |
| `ProcessInput`, `Start`, `Process` | One child with explicit executable, argv, cwd, complete environment and request, positive request and frame bounds, discarded stderr, context-bound cancellation and reaping | Request DTO/marshaling, argv values, numeric limits, frame meaning and incomplete-result policy |
| `OpenContainedRoot`, `ContainedRoot` | Held root access, containment, bounded regular-file reads, ordered NFC directory observation, missing probes and contained links | Wire entries, source/config roster meaning and freshness decisions |
| `NewSubjectRoots`, `SubjectRoots` | Effective lexical and symlink subject roots and overlap rejection against caller-supplied candidates | Family/profile/executable candidate selection and admission/start timing |
| `TrustedDirectory`, `RegularFileSHA256` | Absolute directory admission and actual-byte file digest | Expected digest policy, compatibility and installed-family precedence |
| `DecodeExactObject` | Exact JSON object grammar, duplicate-key rejection and strict target decoding through `jcs` and JSON | Allowed/required fields, DTOs, frame order and field semantics |

Shared code imports no language adapter, application port, domain package or private wire DTO. A new
external adapter implements the existing `port.Adapter` contract and composes only the mechanics it
needs. No generic base adapter, plugin registry, universal protocol or language switch is added.
Caller context is passed to runtime helpers. Installed construction resolves subject roots at
admission and before each start without caching, and uses an explicit background context only for
its synchronous constructor admission.

### Adding another collector

1. Implement the existing `port.Adapter` and emit typed records through `port.AnalysisRecordSink`.
   Keep language identity, supported scope, protocol/request/DTO/frame order, semantic validation,
   family/profile admission, mapping, diagnostics and observation policy in the new adapter.
2. Compose the concrete helpers the adapter uses. Call `collector.Start` with explicit process
   inputs and positive bounds. Use `collector.OpenContainedRoot` for all contained reads and
   observation.
   Use `collector.NewSubjectRoots` with `RejectOverlap` at admission and before every start.
   Use `collector.TrustedDirectory` and `RegularFileSHA256` for trusted artifacts, and
   `collector.DecodeExactObject` for strict frames/profiles. Translate neutral `DirectoryEntry`
   values to the adapter's private entry type.
3. Add only approved selection, explicit composition in `cmd/di`, guard/hook context and receipt
   changes for that language. Keep Go's canonical framing, verifier, policy, findings and rendering
   authoritative. Do not weaken containment, cancellation, safe non-pass or fresh rechecks.
4. Add evidence at the owning boundary: shared mechanics for shared contracts, adapter tests for
   language policy, and separate prepared-product evidence for real collector behavior. Update
   affected adapter, website, installation and release contracts in the same approved change.

## Workflow evidence and authority

Guard context is a closed language-specific value. Stable collector compatibility and normalized
projects must match, while configuration, required-source and resolution-input digests describe each
snapshot and may change during ordinary source work. Reached-control inspection reuses completed
analyses and both snapshots' union without another collector or a global discovery cache.

Go and TypeScript hook receipts, replay and receipt compatibility are owned by the
[hook contract](../dev/LOCAL_HOOKS.md). Read the [guard contract](../dev/POLICY_GUARD.md) before
changing these boundaries.

The [Action](../dev/GITHUB_ACTION.md) is a thin trusted caller, not another policy or approval
engine. A technically ready policy/control proposal still requires independent owner approval.
Subject files are data, and a static pass is not proof of every runtime dependency or an operating-
system sandbox. Do not repair a mismatch by weakening policy, changing scope or silently advancing
an approved baseline.

# Valado architecture

Valado is an advisory dependency-boundary CLI with a language-independent policy core. It checks
developer-declared boundaries, not inferred architecture or transitive dependency closure. Native
Go analysis runs in process without network resolution. The private Rust TypeScript collector
produces facts through public Oxc APIs. Go owns policy, applicability, canonical verification,
finding identity and rendering for every adapter.

## Documentation and implementation boundary

Markdown MUST explain purpose, ownership, invariants and decisions, then link the authoritative
implementation. It MUST NOT contain Bash implementation logic or duplicate executable workflows.
Keep contributor guidance here, adapter support in [adapter contracts](../adapters/README.md),
commands in their owning CLI, and release operations in [CI and release](CI_AND_RELEASE.md).
Public references must match the source revision before they replace an implementation contract.

## Ownership and dependency direction

Packages MUST depend inward:

```text
cmd/di -> internal/adapters
cmd/di -> internal/application
internal/adapters -> internal/application -> internal/domain
internal/adapters -> internal/domain
```

- `cmd/di` alone constructs and wires dependencies. `cmd/valado` is only the process entry point.
- Domain code owns policy/analysis values and pure decisions. It imports no application, adapter,
  Cobra, YAML, JSON Schema, Go parser or `go/packages` types.
- Application code owns use cases and consumed ports, never concrete adapters or external types.
- Adapters translate external representations at their boundary into domain or port values.
- `schemas` owns the public asset and embedded bytes, with no policy logic or application/adapter
  imports.

A responsibility MUST stay with its owner. Moving policy, validation or presentation across layers
requires an explicit architecture decision, not a convenient local import.

Concrete external-collector mechanics are adapter-owned in
[`internal/adapters/analysis/collector`](../../internal/adapters/analysis/collector/). Language
adapters compose them and retain their own profile, request, wire, freshness and mapping policy.

## Composition root: `cmd/di`

DI owns the object graph, not component behavior. Read this section before adding a constructor,
factory or startup dependency.

### Allowed responsibilities

- Capture raw arguments, streams, build identity, environment values and host locations.
- Pass settings through explicit typed configuration to owning constructors and validators.
- Assemble supported concrete adapters, use cases, renderers and the CLI entry point. A late-bound
  factory MAY remain here when it only assembles that graph from a validated selection.
- Execute the assembled entry point and report startup/composition failures through its contract.
  Calling a component that performs I/O does not transfer its behavior to DI.

### Responsibility placement

| Responsibility | Owner |
| --- | --- |
| Construction, wiring and raw startup inputs | `cmd/di` |
| Arguments, invocation validation and command presentation | CLI adapter |
| Use-case sequencing, applicability and consumed ports | Application |
| Policy, analysis values and domain invariants | Domain |
| Installation discovery, Homebrew/XDG precedence, canonical paths and tool admission | Owning infrastructure adapter |
| Filesystem, processes, network or persistence | Adapter for that external boundary |
| Rendering and serialization | Output adapter |

DI MUST NOT scan for tools, interpret installation layouts, resolve symlinks, choose fallback,
validate analysis evidence or implement retries, even in a short helper. Non-entrypoint packages
MUST NOT import `cmd/di`. Use a small concrete API/configuration at real boundaries, not a relocated
composition library, generic utilities, functional options, registries or speculative interfaces.
Test component behavior at its owner. DI tests protect meaningful startup/wiring outcomes, not
source shape or duplicate installation tests. Passing size/lint checks does not prove ownership.

## Typed boundaries

Introduce a named type when a semantic mix-up crosses a boundary or a value carries an invariant.
`RepositoryTarget`, logical paths, policy/finding identities and analysis records are such values.
Cohesive local helpers MAY use ordinary primitives where a wrapper protects nothing.

The selected-root unit is the nonempty logical path `.` with zero segments. Empty means absent
evidence. `.` is never a file location or config provenance. Root files keep names such as
`root.go`. Selectors retain normal semantics: `**` matches zero segments, while `*` and captures
require a segment. A `.` component overlaps a `**` component. Ambiguous source rules are invalid,
while target matching remains additive.

Validate each invariant once at its owner: target resolution establishes containment, manifest
validation establishes an immutable plan, stream verification admits adapter evidence, and output
adapters establish path-safe rendering. Inner code trusts those validated values, without weaker
fallback or repeated defensive validation.

## Analysis evidence contract

An adapter emits one ordered stream of typed `AnalysisRecord` values. Project dependency edges
carry resolved repository-relative target units plus canonical import identities. External and
standard-library edges carry no target unit. Targets participate in framing/digests and derive
from contained resolved inputs, never guesses. Missing resolution produces incomplete evidence.

The Go capability records describe canonical package identity, classification, project target,
package-level declarations and direct references with logical locations/object kinds. They
participate in framing, digest and verified per-kind counts, but not public `summary.edges`.
Package identity, target membership, member existence and function-use verdicts stay with the
application/domain. Capability targets can be path components or exact imports selecting one
canonical package. See [analysis values](../../internal/domain/analysis/).

Only the Go adapter admits an empty stream without a root module for an otherwise empty root
containing empty directories, the selected policy and root Git metadata. Contained handles detect
replacement. Other entries, symlinks, unreadable inputs or inspection errors remain
`root-module-missing` and incomplete. The core infers no language/source assumption from this case.

## Selected TypeScript facts boundary

The CLI maps `--adapter go|typescript` and repeatable `--project` into closed application values.
Go is default and rejects project selectors. Omitted TypeScript selection uses root `tsconfig.json`
and supported references. Explicit projects replace that default as one normalized contained union.
Diff applies the same selection independently on each root. Selection never comes from policy YAML,
subject scripts or extension inference. [Adapter ownership](../adapters/ARCHITECTURE.md) and
[TypeScript support](../adapters/TYPESCRIPT.md) own the detailed facts and supported scope.

Public Oxc parser, semantic and resolver APIs produce private source/context/input, occurrence,
target and diagnostic facts. [Private wire types](../../collectors/typescript/src/protocol/wire.rs)
stay inside the adapter. Go admits trusted protocol/profile/lock/host, executable and exact build
compatibility, validates bounded evidence and rechecks observed source/input identities before
completing the canonical stream. Go's `CanonicalFrame` and verifier alone own canonical framing,
counts and digests. Required coverage, real targets, occurrences and locations cannot be invented.

One admitted child handles each complete selected analysis. Cancellation and process, transport or
evidence failures are safe non-pass, with no raw stderr/host paths, retry or alternative collector.
Supported static forms cover the required roster. Excluded arbitrary runtime loaders alone do not
make static analysis incomplete. Missing required inputs, supported-form resolution failures and
incompatible profiles do. TypeScript capability resolution is unavailable and cannot be ignored.
This is neither a complete runtime graph nor an operating-system source sandbox.

Installed construction selects one trusted Homebrew/XDG family from the core location. Family,
profile and executable paths, including symlink targets, stay outside original and actual subject
roots. Guard/hook construction carries the original repository as well as diff/temporary roots.
The adapter checks actual roots before starting its child. No subject/PATH search, cross-family
fallback, download or build occurs during checking. Subject-owned tooling is unavailable evidence.
An ordinary `dev` core uses the same family admission and only its exact development profile.
The opt-in suite takes prepared core/collector/lock/source paths and builds nothing. Rebuild before
use under [collector preparation](COLLECTORS.md#prepared-product-checks), not source-scanning
freshness or installed fallback. Missing/incompatible preparation is incomplete, not permission
to run Go or an older tool.

Workflow context is language-specific. Stable adapter/protocol/profile, normalized projects and
admitted compatibility must match. Go-computed configuration, required-source and resolution-input
digests describe each actual snapshot and can change during source work. Reached controls and
summaries belong to those same validated analyses. Clear earlier operation evidence rather than
starting another child or keeping a global, persistent, cross-invocation/source cache.

## Policy manifest contract

Every read follows one pipeline:

```text
validated RepositoryTarget -> strict YAML node gate -> bundled Draft 2020-12 schema
-> semantic compilation -> immutable policy.PolicyPlan
```

The manifest adapter owns YAML/schema/parser types. Domain policy owns plan values. Reject anchors,
aliases, merge/duplicate/non-string mapping keys, multiple documents, unsupported scalar tags and
explicit tags exposed as `Node.TaggedStyle`. The non-specific bare `!` is the sole exception:
pinned yaml/v3 erases it before exposing a node. Add no raw lexer or dependency to recover it.

Embed `schemas/valado.schema.json` byte-for-byte, explicitly select Draft 2020 and deny external
schema loading. A drift test protects the published/embedded bytes. Schema rejects unknown keys
and invalid public shape. Semantic compilation owns cross-field/repository-dependent rules through
domain constructors and `NewPolicyPlan`, including selectors, identities, references, duplicate
imports/rules, contexts, capability shadowing, exception expiry and positive `limits.max_findings`.
An exception expires at 00:00:00Z on the day after `expires_on`.
`apiVersion` remains `valado.soulcodex.link/v1alpha1`. Other versions are invalid policy.
Only composition/technical rules may allow all first-party targets, expanding path components,
never exact-import components. Capability rules cannot broadly allow their capability target.

[Policy values and hashing](../../internal/domain/policy/) own typed rule kinds, all-first-party
allow targets, capability constraints and semantic identity. Comments, key order, equivalent
quoting, source locations and omitted/explicit `standard` do not affect `PolicyHash`. Reasons,
owners, references, expiry, contexts, kinds and limits do. Diagnostics expose only safe
repository-relative provenance and logical positions, never host paths or parser/schema text.

## Init contract

[Init](../../internal/application/init/) resolves a `CreateTarget` and creates only its selected
config with exclusive creation. The
parent must exist and stay contained through held root/parent handles. Existing paths, including
dangling/escaping symlinks, are never overwritten. Failure cleanup cannot unlink a replaced path.
Invalid invocation/destination exits `2`. No CI, ownership, provider or branch artifact is created.

The starter declares positive `limits.max_findings`, infers no architecture and retains the
release-updated first-line schema modeline:

<!-- x-release-please-start-version -->
```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/valado/v0.2.2/schemas/valado.schema.json
```
<!-- x-release-please-end -->

## Baseline-aware guard contract

[Guard](POLICY_GUARD.md) owns exact approved-base/candidate snapshots, cumulative mixed-change
refusal, language-specific context and technical readiness distinct from owner approval. Its pure
decision and existing analysis contracts remain independent of Git, transport and provider approval.
[Local hooks](LOCAL_HOOKS.md) own receipt-bound context, staged replay, v1/v2 compatibility,
launcher identity, runtime selection and removal. Local feedback is not remote approval or same-user
tamper protection. The independently versioned [Action](GITHUB_ACTION.md) is a thin trusted caller,
not another evaluator. Mandatory invocation and independent approval stay with consumers.

## Result rendering boundary

[JSON output adapters](../../internal/adapters/output/json/) own typed envelopes and RFC8785
canonical JSON with one trailing newline. Text renders the same result and directs machines to
JSON. Arrays remain arrays. Omit unavailable policy hashes, config provenance and optional evidence.
Summaries count full evidence before deterministic bounded retention at `limits.max_findings`.
Truncation includes every bounded report/finding list, not only visible findings.

Output never contains host paths, environment values, raw causes/parser/adapter text, accepted-edge
traces or unsafe user literals. Boundary adapters translate failures to stable safe
codes/provenance. Application catalogs supply fixed messages. Pre-compilation and
adapter-description failures have no finding ID. Baseline findings sort by code/location/message.
Compiled findings use stable `f1_` IDs, deduplicate by ID and sort by ID. Error precedence is
invalid-policy, incomplete, violation.

## Config-check result contract

[Config check](../../internal/application/configcheck/) validates policy, capabilities and
applicability, not ordinary dependency permission. Its results are pass, incomplete or
invalid-policy, never violation. A diagnostic-free verified empty stream passes. Safe reports
describe components, overlaps, context mode/value counts and coverage. Complete analysis can include
a report even when applicability/capability findings invalidate policy. Target/manifest/analysis
failures omit it. Exact counts precede bounded lists. Inference reports observed contexts. Declared
mode compares observations to exact lower-kebab declarations, with dormant declarations valid.
Missing coverage, ambiguous source rules and definite capability mismatches are invalid-policy.
Unresolved evidence is incomplete. Reports expose no accepted source/dependency pairing or
dependency-identity list.

## Policy diff result contract

[Policy diff](../../internal/application/policydiff/) validates both explicit contained roots
through the config-check pipeline at one application-captured evaluation instant, including
exception expiry. It invokes no Git and compares neither source nor raw YAML. The domain canonical
projection owns both semantic hashing and comparison. Preserve typed component/allow distinctions
and hash metadata. Equal semantics yield no changes. Different hashes require a change.

Non-pass preserves side-labeled safe findings, performs no comparison, omits equivalent, emits no
changes and exits `1`. A completed comparison exits `0`, even when not equivalent. Invalid
invocation exits `2`. Count all changes, then retain a deterministic entity/identity/action prefix
using the smaller positive side limit, with limits first. Only validated safe fragments are emitted.
Capability and exception reason/owner/reference text becomes SHA256 fingerprints, not raw output.

## Check result contract

[Check](../../internal/application/check/) evaluates verified direct edges. A compiled result
carries its policy hash and only applicable safe finding subjects. Capabilities authorize direct
references to declared exported package-level functions. Definite identity/target/member mismatches
invalidate policy, while unresolved source/type evidence is incomplete. Context comes from the
winning source component and first canonical capturing selector, never ambiguous/absent selection.
In declared mode, undeclared observed values violate policy. Inference does not. Dormant
declarations are valid. A pass has no findings or accepted-edge trace.

## Explain result contract

[Explain](../../internal/application/explain/) parses the exact finding ID before target resolution
and reruns the same full check. The ID never narrows analysis or selects a cached result. Observe
findings before retention and choose duplicate evidence deterministically. A completed violation
with the requested ID returns only that finding and safe facts from the same evaluator decision.
Never emit capability/exception reason, owner or reference text. Blocked evidence preserves normal
precedence without partial explanation. A missing/stale ID yields incomplete `finding-not-observed`,
no stable ID and exit `1`, never a stale pass. Invalid invocation exits `2`.

## Ports

Application ports are sized to their consumer. Add an interface only for a currently consumed
capability, not to mirror an external API, anticipate a second implementation or ease one test.
Concrete adapters satisfy ports through ordinary method sets. Compile-time assertions MAY prove it.

## Contract changes

Changes to result envelopes, finding identity, schema bytes, exits or cross-layer contracts MUST
update affected contracts and website claims in the same functional change. Do not widen DI, add a
second path for one capability or move external types inward. Read the
[Go guide](CODE_STYLE_AND_GUIDES.md) and relevant contract before changing its owner. Contributor
checks do not authorize releases.

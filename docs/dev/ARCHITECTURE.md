# Valado architecture

Valado checks developer-declared architectural boundaries through declarative fitness checks. Its
language-independent policy core compiles the components and rules in `valado.yaml` into a plan and
reports `pass`, `violation`, `incomplete`, or `invalid-policy`. Native Go analysis runs in process
and observes direct imports in the selected local build context without network resolution.
TypeScript analysis uses a private native Rust facts producer through public Oxc APIs. The Go core
retains policy, applicability, canonical verification, findings and rendering for both adapters.
Valado does not infer architecture or compute transitive dependency closure. Language support
follows each verified adapter contract, not the policy schema alone. Product behavior is defined
by the tested public contracts. This document records the boundaries every change must preserve.

## Documentation and implementation boundary

Markdown MUST NOT contain Bash implementation logic. Runnable process logic belongs in its
owning code or configuration, not in Markdown. Documentation MUST explain the context, purpose,
boundaries, invariants, and decision points needed to understand a process, and point readers to
the authoritative implementation and relevant checks. It MUST NOT duplicate the implementation.
These signals guide maintainers and agents to the source of truth.

## Ownership and dependency direction

Packages MUST depend inward:

```text
cmd/di -> internal/adapters
cmd/di -> internal/application
internal/adapters -> internal/application -> internal/domain
internal/adapters -> internal/domain
```

- `cmd/di` is the sole composition root. It alone constructs adapters, application use cases,
  configuration, and output destinations, then wires them together. `cmd/valado` is the process
  entry point and MUST NOT construct dependencies.
- `internal/domain` owns policy and analysis values and pure domain services. It MUST NOT import
  application, adapter, Cobra, YAML, JSON Schema, Go parser, or `go/packages` types.
- `internal/application` owns use cases and the ports they consume. It MUST depend on domain values
  and its own interfaces, never on a concrete adapter or a third-party representation.
- `internal/adapters` owns external integration. An adapter MUST translate external types at its
  boundary and pass only domain values or port values inward.
- `schemas` owns the public schema asset and its embedded bytes. It MUST contain no policy logic and
  MUST NOT import application or adapter packages.

A package MUST NOT be added to a layer when its responsibility belongs to another layer. Moving a
check, policy decision, or rendering concern across a boundary requires an explicit architecture
change, not a local import.

## Typed boundaries

A named type MUST be introduced where a semantic mix-up crosses a boundary or where the value
carries an invariant. `RepositoryTarget`, logical paths, `PolicyHash`, `FindingID`, policy
identities, and analysis records are boundary types. A logical path distinguishes a zero value
from the selected-root unit: the root is the non-empty value `.` with zero segments, while an
empty value remains absent evidence. `.` is never a file location or config provenance.

Cohesive local helpers MAY use ordinary `string`, `int`, `bool`, `[]byte`, or `time.Time` when their
role is unambiguous and a wrapper would validate or protect nothing.

Untrusted input MUST be validated at the boundary that owns the invariant:

- repository target resolution establishes root and config containment before any read or analysis;
- strict manifest validation establishes policy shape before an immutable plan exists;
- stream verification establishes adapter evidence integrity before evaluation;
- output adapters establish repository-relative, path-safe rendering.

Inner code MUST trust the validated value instead of re-validating it defensively or silently
substituting a weaker fallback.

## Analysis evidence contract

An adapter emits one ordered stream of typed `AnalysisRecord` values. A `project` dependency edge
carries the resolved repository-relative logical target unit in addition to the canonical import
identity; `external` and `standard-library` edges carry no target unit. The target unit participates
in stream framing and the digest. An adapter that cannot resolve it emits safe incomplete evidence
instead of guessing, and the Go adapter derives it only from the contained resolved package
directory.

The Go adapter represents a package at the selected repository root as the logical unit and project
target `.`; a module root below it keeps its ordinary relative path. Root matching follows normal
selector semantics: `**` includes its zero segments, `*` and captures require a segment, and a `.`
component overlaps a `**` component. An overlapping source unit with more than one applicable rule
is ambiguous, while target matching stays additive.
The root source and target flow through the existing typed records, framing, digest, evaluation, and
outputs. Root files keep ordinary logical locations such as `root.go`; the adapter and application
location constructors reject `.` as a file location or config provenance.

When a policy declares capabilities, the Go adapter adds typed `CapabilityPackage` and
`CapabilityUse` records. A `CapabilityPackage` carries the resolved canonical package identity, its
dependency classification, a logical target unit when the package is project-selected, and the
declared member objects that exist as package-level declarations. A `CapabilityUse` carries one
direct reference from a source unit to an object declared by a capability package, with its
repository-relative logical location and object kind. Both record kinds participate in framing, the
digest, and verified per-kind counts; they never increment the public result `summary.edges`. The
adapter reports resolution evidence only. Package identity, target membership, member existence, and
function-use verdicts remain application or domain decisions. A capability target may be a path
component, matched by the resolved logical target unit, or an `imports.exact` component, matched by
the canonical dependency identity of exactly one selected package.

The Go adapter emits a valid empty stream when the selected root has no `go.work` or root `go.mod`
and contains only empty directories, the selected policy file, and root Git metadata: a `.git`
directory or gitfile. This exception is local to the selected Go adapter and never claims that
non-Go source was analyzed. The inspection uses contained directory handles and detects replaced
directories, so symlink or path replacement cannot produce a false-empty result. Any other entry, a
symlink, an unreadable entry, or an inspection error remains `root-module-missing` and incomplete.
The language-independent core takes no language, module, or source assumption from this exception.

## Selected TypeScript facts boundary

Cobra maps `--adapter go|typescript` and repeatable `--project` into one closed application
selection. Go remains the default and accepts no project selector. TypeScript's omitted selection
uses root `tsconfig.json` and supported references. Explicit projects replace that default and form
one normalized contained root-relative union, not separately passing per-project checks. Diff uses
the same selection independently on each root. Selection never comes from policy YAML, subject
scripts or source-extension inference. `cmd/di` alone constructs the selected adapter and use cases.

The native component at `tools/typescript-collector` produces private source/context/input,
occurrence, target and diagnostic facts. Its public Oxc parser, semantic and resolver APIs do not
own policy decisions, finding identities or canonical records. The
[private wire types](../../tools/typescript-collector/src/protocol/wire.rs) stay inside the adapter
boundary. Go admits trusted protocol/profile/lock/host and executable identity, plus exact installed
build compatibility. Checkout construction validates the returned build identity against its trusted
compiled output instead of inventing a version from a package manifest. Go validates the complete
bounded wire evidence and rechecks observed source/input identities before completing the existing
canonical record stream. Go's `CanonicalFrame` and verifier remain the only canonical
framing/count/digest owners. Required source coverage, actual project targets, occurrence
multiplicity and logical locations cannot be replaced with invented edges or weaker fallback.

One admitted child handles each complete selected analysis request. Cancellation and process,
transport or evidence failure remain safe non-pass, without raw stderr/host paths, retry or another
collector. Supported static forms are checked across the complete required source roster. Excluded
arbitrary runtime loaders alone do not make an otherwise complete static check incomplete, but
missing required inputs, failed supported-form resolution and incompatible profiles do. Capability
resolution remains unavailable for TypeScript, so requested unsupported semantics cannot be ignored.
This is not a complete runtime graph or an operating-system source sandbox.

Installed construction selects one trusted Homebrew or XDG family from the core location and admits
its fixed executable/profile metadata. It never searches a subject/PATH tool, crosses to another
family, downloads or builds during checking. Installed family, profile and executable paths must be
outside every subject root, including resolved symlink targets. Selected construction carries both
diff roots and the original guard/hook repository root, not only temporary analysis snapshots. The
adapter checks actual analysis roots again before starting its child. A subject-owned installed
component is unavailable evidence, never permission to execute it. The tagged contributor path
instead accepts an explicit trusted checkout and fixed outputs. Ordinary binaries contain no
development environment lookup. [Contributor preparation](native-collector/BUILD.md) rebuilds before
use, not by scanning source freshness. Missing or incompatible preparation is incomplete, not
permission to run Go or an older installed tool.

Workflow context is language-specific. TypeScript compares stable adapter/protocol/profile,
normalized projects and admitted native compatibility. Separate Go-computed configuration,
required-source and resolution-input digests describe the exact baseline and candidate snapshots.
Those digests may change during ordinary source work and are not stable-context equality fields.
The adapter retains only operation-owned summaries and reached controls from the same validated
analyses, clears earlier evidence before a later analysis, and does not start another child merely
to inspect controls. There is no global, persistent, cross-invocation or full-source cache.

## Policy manifest contract

Every manifest read performs the same pipeline:

```text
validated RepositoryTarget -> strict YAML node gate -> bundled Draft 2020-12 schema
-> semantic compilation -> immutable policy.PolicyPlan
```

The manifest adapter owns YAML, schema, and parser types; the plan and its values come from
`internal/domain/policy`. The node gate rejects anchors, aliases, merge keys, duplicate mapping
keys, non-string mapping keys, multiple documents, and unsupported scalar tags. It also rejects
every explicit tag that the pinned `yaml/v3` parser exposes through `Node.TaggedStyle`. The one
accepted exception is the non-specific bare `!` form, which that parser erases before exposing a
node, gives ordinary implicit resolution, and cannot distinguish from an untagged value. No raw
lexer or additional dependency is used to recover the erased form.

The published `schemas/valado.schema.json` is embedded byte-for-byte and compiled into an
in-memory Draft 2020-12 resource with the `$schema` declaration present. The compiler sets the
Draft 2020 draft explicitly and installs a deny-all external loader, so a schema reference, file,
or HTTP fetch cannot become a runtime resolution path. A drift test keeps the embedded and
published bytes identical. The schema rejects unknown keys and expresses the public YAML shape.
`apiVersion` is `valado.soulcodex.link/v1alpha1`; any other version is invalid policy. Cross-field
and repository-dependent rules belong to semantic compilation.

The semantic compiler validates selectors, identities, references, duplicate exact imports,
duplicate source rules, contexts, capability shadowing, exception expiry, and limits through the
domain constructors and `NewPolicyPlan`. `limits.max_findings` is required and positive. An
exception is evaluated at an explicit instant and is invalid from 00:00:00Z on the day after
`expires_on`.
Diagnostics carry only the repository-relative config provenance and logical one-based line and
column; they never expose a host path or raw YAML or JSON-Schema error text.

A rule kind is `standard`, `composition`, or `technical`; an omitted kind is `standard`. The
`allow.components` spelling `"*"` is legal only in a composition or technical rule. It compiles to
a typed all-first-party target that expands to declared path components only, never to
`imports.exact` external target components. A standard rule using `"*"` is invalid policy, and a
rule that names a capability must not broadly allow that capability's target component, including
through `"*"`.

`PolicyHash` covers typed rule kind and the all-first-party target representation. Comments, YAML
key order, quoting that decodes identically, source locations, and an omitted versus explicit
`standard` kind do not change the hash. Reasons, owners, references, expiry, contexts, kinds, and
finding limits do.

## Init contract

`valado init [root] --config <file>` resolves a `CreateTarget`, then creates its selected config
file with exclusive creation. The parent must already exist and remain contained. Creation uses
contained root and parent directory handles, so path replacement cannot redirect the write outside
the root, and failure handling never unlinks a possibly replaced path. An existing path, including a
symlink, a dangling symlink, or an escaping symlink, is never overwritten. The command creates no
other file, and an invalid destination or invocation exits `2`.

The starter manifest is valid for an empty repository, declares an explicit positive
`limits.max_findings`, infers no architecture, and starts with the exact modeline:

<!-- x-release-please-start-version -->
```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/valado/v0.1.0/schemas/valado.schema.json
```
<!-- x-release-please-end -->

Text output reports the repository-relative created path and short next steps with a link to the
repository documentation. It never creates CI, ownership, provider, or branch artifacts.

## Baseline-aware guard contract

`valado guard` compares exact approved-base and candidate snapshots, rejects cumulative mixed
policy/other-file changes and reports full technical readiness separately from owner approval.
Read the [guard contract](POLICY_GUARD.md) before changing its pure domain decision, application
assessment collaborators, Git snapshot, Go-input, CLI or JSON DTO boundary. Native integration stays
behind application-owned ports. Domain decisions and existing analysis contracts remain independent
of Git, transport and provider approval.

Managed local hooks replay the same guard from exact receipt-bound context and staged evidence. Read
the [local hook contract](LOCAL_HOOKS.md) before changing enrollment, v1/v2 receipt compatibility,
launcher/digest ownership, runtime selection or removal. Local submission feedback is not remote
policy approval or a same-user tamper-proof control.

The independently versioned GitHub Action is a thin trusted caller, not another policy evaluator.
Read the [Action consumer contract](GITHUB_ACTION.md) before changing its acquisition,
event/revision binding, result outputs or consumer workflow example. Consumer-owned mandatory
invocation and independent approval remain outside both the Action and the CLI.

## Config-check result contract

`valado config check` publishes `ConfigCheckResult` with `apiVersion`
`valado.soulcodex.link/v1alpha1`, `kind` `ConfigCheckResult`, and `result` limited to `pass`,
`incomplete`, or `invalid-policy`. It never evaluates ordinary allowed or denied dependency edges,
so it never reports `violation`. `policyHash` appears only after successful compilation. `config` is
the repository-relative logical provenance when a target produced one, and both fields are omitted
when unavailable. `summary` carries exact safe counts, including `truncated`, and `findings` is
always an array. Capability declarations are validated against typed package identity,
target-component membership, and resolved member existence; definite mismatches are
`invalid-policy`, while unresolved source or type evidence remains `incomplete`. A diagnostic-free
verified stream with zero units is a completed pass. The Go adapter's bounded empty-repository
exception is the only path where a missing module can produce that stream.

A completed, diagnostic-free verified analysis carries a safe `report`. Target or manifest failures
and results carrying analysis diagnostics omit it. The report contains only applicability evidence:

- `components` lists every declared component in name order with `paths` or `imports.exact` kind,
  distinct matching source and project-target unit counts, distinct matching exact-import identity
  count, and the component's source rule when one exists;
- `overlaps` lists the distinct source units that match more than one path component;
- `contexts` carries `inferred` or `declared` mode, observed values, declarations, dormant
  declarations, and undeclared observations. Each context array is paired with an exact count field
  such as `observedCount`; declaration, dormant, and undeclared semantics are computed
  from the full sorted observed and declaration sets before output is bounded. Inference mode sets
  `inferred` equal to `observed`, including their counts, and emits no declaration lists; declared
  mode compares observed values to lower-kebab declarations exactly, including case;
- `coverage` carries distinct unclassified source units, distinct unclassified project target units,
  and distinct source units with more than one applicable source rule.

Every report context list, report unit list, and retained finding list is bounded by
`limits.max_findings`, keeping a deterministic sorted subset while counts remain exact.
`summary.truncated` is true when a finding list or any report context or unit list overflows. The
report is also present when capability or applicability checks make the result `invalid-policy`. It
never exposes an accepted source-to-dependency pairing, dependency-identity list, edge-to-location
pairing, raw adapter text, or absolute path, and it does not imply that source conforms to ordinary
dependency policy. Unclassified source or target units, ambiguous source rules, undeclared contexts,
and capability mismatches are fixed safe `invalid-policy` findings.

A baseline finding carries only its safe `state`, lower-kebab `code`, fixed safe `message`, and
optional logical `location` with a positive line and a column only when known. It deliberately has
no `id`: a failure before semantic compilation has no policy hash from which a stable finding
identity could be derived. Findings sort by code, location, then message.

JSON is the machine contract: the typed envelope is marshaled, transformed with RFC 8785 canonical
JSON, and written with one trailing newline. Text renders the same typed result for people, and help
directs scripts and CI to JSON. Neither output contains an accepted dependency edge, absolute path,
environment value, raw parser or tool text, raw cause, or other user-controlled literal that can
carry a host path. Target and manifest adapters translate private failures into safe stable codes
and logical provenance; the application selects fixed messages from its own catalog and does not
render adapter messages or unwrapped causes.

## Policy diff result contract

`valado policy diff <base-root> <candidate-root>` accepts exactly two nonempty explicit repository
roots. `--base-config` and `--candidate-config` resolve from their corresponding root and must
remain canonically contained. The command never invokes Git, compares source code, or compares raw
YAML bytes. It validates each side through the same `configcheck.ValidateAt` operation used by
`valado config check`, so target safety, strict manifest compilation, adapter capability validation,
the verified analysis stream, diagnostics, contexts, coverage, and semantic hashing are never
split into a compile-then-revalidate path.

Both sides are validated at one evaluation instant captured at the application boundary. That
instant is passed to strict manifest compilation and to the applicability evaluator, so exception
expiry around midnight cannot depend on which root was compiled first. Ordinary `check` and
`config check` capture one instant per command through the same manifest port.

`PolicyDiffResult` uses `apiVersion` `valado.soulcodex.link/v1alpha1` and `kind`
`PolicyDiffResult`. `result` is `pass`, `incomplete`, or `invalid-policy`. A completed comparison
has both policy hashes and `equivalent`; `equivalent` is absent from a non-pass result. A compiled
side supplies its policy hash even when later applicability validation fails. Target or manifest
failure supplies no hash. `summary.changes` is the exact semantic change count and
`summary.truncated` reports whether the retained `changes` array omits entries. `changes` and
`findings` are always arrays.

A non-pass diff preserves the failing sides' safe baseline findings, each labeled `base` or
`candidate`, and performs no comparison. `invalid-policy` takes precedence over `incomplete`, which
takes precedence over any pass side. A non-pass result never claims `equivalent`, never reports
changes, and exits `1`. A completed comparison exits `0` even when `equivalent` is false. Invalid
invocation, including wrong root count, an empty explicit root, or an unsupported format, exits `2`.

The comparison consumes the canonical projection owned by `internal/domain/policy` and used by
`PolicyHash`; it does not reconstruct policy semantics independently. Components match by name,
rules by ID over non-allow attributes, allow entries by rule ID plus typed target, capability, or
kind identity, capabilities by name, exceptions by ID, and contexts and limits as singleton
entities. Component fragments preserve `paths` versus `imports.exact`. Allow-entry fragments
preserve component, `same`, wildcard, capability, and kind distinctions. A semantic hash difference
must produce at least one change, and equal semantics must produce none.

Changes sort deterministically by entity type, then stable identity, then action. Limits sort first
so a limit change remains visible when the new bound truncates other changes. The bound is the
smaller of the two validated plans' positive `limits.max_findings` values. Every change is counted
before the deterministic prefix is retained. Each change carries only a safe before/after fragment
of fields that participate in the policy hash. Component selectors and dependency identifiers come
from validated policy types; user-controlled capability and exception `reason`, `owner`, and
`reference` text is never emitted. Those fields appear only as deterministic SHA-256 fingerprints,
which still distinguish metadata-only changes.

JSON is the machine contract and is written as RFC 8785 canonical JSON with one trailing newline.
Text renders the same typed result, and help directs scripts and CI to JSON. Neither output contains
an absolute path, environment value, raw YAML or parser text, accepted dependency edge, or a
broadening/tightening judgment.

## Check result contract

`valado check` publishes `CheckResult` with the same `apiVersion`, canonical JSON, and safe text
discipline. Its `result` is one of `pass`, `violation`, `incomplete`, or `invalid-policy`, and state
precedence is `invalid-policy`, then `incomplete`, then `violation`. `summary` carries exact unit,
edge, and state counts plus `truncated`; retained findings are bounded by `limits.max_findings`,
deduplicated by ID, and sorted by canonical finding ID.

A compiled result carries `policyHash`, repository-relative config provenance, and structured
findings with stable `f1_` IDs and only applicable safe subject fields (`source`, `dependency`,
`rule`, capability, or context). A capability rule authorizes only direct references to its declared
exported package-level functions; package identity, target membership, and member-existence
mismatches are `invalid-policy`, and unresolved source or type evidence stays `incomplete`. Context
observation uses the winning source component and its first canonical matching selector carrying
`{context}`; an ambiguous or absent source selection emits no context. An observed context value is
a safe single logical-path segment that preserves its observed case and value. In declared mode,
each distinct observed value absent from the lower-kebab declarations produces one
`undeclared-context` violation with only a context subject and the fixed message
`the observed context is not declared`; inference mode never fails for an undeclared context. A
declared value missing from observed evidence is dormant and valid. A target or manifest failure
before compilation has no policy hash or finding ID. An adapter-description failure also has no
finding ID because no adapter identity is available, so it is rendered as the same safe baseline
incomplete result. Baseline findings carry only fixed safe state, code, message, and logical
location. A pass has no findings and no accepted edge trace.

## Explain result contract

`valado explain <finding-id> [root] --config <file>` requires exactly `f1_` followed by 64
lowercase hexadecimal characters. The ID is parsed before target resolution; malformed syntax,
wrong argument counts, and unsupported formats exit `2`. The command resolves its
`RepositoryTarget` by the same rule as `check`, including explicit-root containment and non-root
config discovery, then calls the same full check execution path. The ID never narrows the
`AnalysisRequest`, files, packages, edges, adapter scope, or verifier run, and no saved result or
cache is used.

`ExplainResult` uses `apiVersion` `valado.soulcodex.link/v1alpha1` and `kind` `ExplainResult`. Its
`result` is `violation`, `incomplete`, or `invalid-policy`; `policyHash` and repository-relative
config provenance appear only when available. `summary` carries the exact counts of the full rerun
and its `truncated` state. A no-match result adds one explain-level `incomplete` finding, so its
summary count includes that fixed finding. `findings` is always an array.

When the run completes with only ordinary violations and the requested ID is observed, `findings`
contains exactly that finding and `explanation` carries its safe policy evidence. Observation
happens before bounded finding retention, so a valid ID need not be among normally rendered
findings. Equivalent duplicate IDs choose the deterministically earliest repository-relative
location, independent of evidence order. The explanation object contains only applicable facts
from the same evaluator decision:

- `source` carries the source unit and matching declared components, plus observed context `value`,
  `mode` (`inferred` or `declared`), and exact `declared` membership when applicable;
- `rule` carries the selected rule ID, source component, kind, allowed target descriptions, and
  allowed kinds;
- `target` carries the project target unit when present, dependency kind, and matching component
  names;
- `decision` carries the evaluator verdict (`allowed`, `denied`, or `unclassified-target`) and the
  capability name, target, package, and functions when a capability governed the edge, or the
  exception ID and expiry when an active exception applied.

Inapplicable evidence is omitted. Capability and exception `reason`, `owner`, and `reference` text
is never emitted because it can contain host paths. The result contains no accepted-edge trace, no
other source-to-dependency pairing, no raw parser or adapter text, and no absolute path.

If the same full run is blocked by `invalid-policy` or `incomplete` evidence, the established
`invalid-policy`, then `incomplete`, then `violation` precedence is preserved, the result carries
the relevant retained blocking evidence, and no explanation is synthesized from partial or invalid
analysis. If the run completes safely without the requested ID, including because the policy hash
changed or the source finding disappeared, the result is `incomplete` with a fixed
`finding-not-observed` finding that deliberately has no stable ID. Both cases exit `1`; explain
never claims a stale finding passed.

JSON is the machine contract and is written as RFC 8785 canonical JSON with one trailing newline.
Text renders the same typed result, and help directs agents, CI, and scripts to JSON.

## Ports

Ports are owned by the application and sized to the consumer. Define an interface only when
application code needs to call a capability behind an adapter. Do NOT create a port to mirror an
external API, to anticipate a second implementation, or to make one test easier. Concrete adapters
MUST satisfy ports through ordinary Go method sets; compile-time assertions MAY prove the
relationship.

## Contract changes

A change that alters a public result envelope, finding identity, embedded schema bytes, exit
behavior, or a cross-layer contract MUST update the relevant project documentation in the same
functional commit. It MUST NOT widen the composition root, introduce a second adapter path for the
same capability, or move external types inward to make a local change easier.

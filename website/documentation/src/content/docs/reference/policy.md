---
title: Policy manifest
description: Exact v1alpha1 fields, selectors, permissions, contexts, capabilities and exceptions.
---

This page describes the **`v1alpha1`** policy API that Valado compiles. The schema remains the
normative field shape: [policy schema](/schemas/valado.schema.json). This page
explains the semantics of those fields.

## Manifest location and schema pin {#manifest-location-and-schema-pin}

By default Valado reads `valado.yaml` at the selected repository root. Pass
`--config` to use another path. A config path must resolve inside the root after
symlink resolution. An outside path is incomplete, not accepted.

For `valado init . --adapter go`, the v1alpha1 starter uses the pinned release modeline:

<!-- x-release-please-start-version -->

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/valado/v0.2.0/schemas/valado.schema.json
apiVersion: valado.soulcodex.link/v1alpha1
analysis:
  adapter: go
components: {}
rules: []
limits:
  max_findings: 100
```

<!-- x-release-please-end -->

The published schema is embedded in the binary and compiled as a local Draft
2020-12 resource. Runtime validation never fetches the URL in the modeline.
The editor uses the release-pinned schema URL. CLI validation works offline.

## Analysis selection {#analysis-selection}

`analysis.adapter` selects `go` or `typescript`. Checks use this value unless overridden with
`--adapter`. If omitted, Go is used. Init records the explicitly selected adapter.

This selects how dependencies are analyzed, not which dependencies are allowed. It does not
change architectural permissions or their `policyHash`. For TypeScript project selection, use
[`--project`](/adapters/typescript/#choose-compiler-contexts), not a manifest `projects` array.

## Strict YAML rules {#strict-yaml-rules}

Every read applies the same gate before schema and semantic validation:

- one YAML document only
- mapping keys must be strings
- duplicate mapping keys are rejected
- anchors, aliases, merge keys, and detectable explicit tags are rejected
- unsupported scalar tags are rejected
- unknown object keys are rejected by the schema.

Diagnostics report the repository-relative config path and logical line and
column when available.

## Top-level fields {#top-level-fields}

| Field          | Required           | Shape                                                          |
| -------------- | ------------------ | -------------------------------------------------------------- |
| `apiVersion`   | yes                | Exactly `valado.soulcodex.link/v1alpha1`.                      |
| `analysis`     | no, defaults to Go | Object containing only `adapter: go` or `adapter: typescript`. |
| `components`   | yes                | Mapping of lower-kebab names to components. May be empty.      |
| `rules`        | yes                | Array of rules. May be empty.                                  |
| `capabilities` | no                 | Mapping of lower-kebab names to capabilities.                  |
| `exceptions`   | no                 | Array of exceptions.                                           |
| `contexts`     | no                 | Non-empty array of lower-kebab names.                          |
| `limits`       | yes                | Object with required positive `max_findings`.                  |

Unknown keys, duplicate rule or exception IDs, duplicate component names, and
duplicate exact imports make the manifest invalid policy.

## Components {#components}

Each component has a lower-kebab name and exactly one selector form.

### Path components {#path-components}

```yaml
components:
  domain:
    paths:
      - internal/domain
```

Path selectors match repository-relative logical source units and project
dependency targets. Selectors are anchored, slash-separated, case-sensitive,
UTF-8, and NFC. They support:

- the complete selector `.` for the selected repository root
- literal segments such as `internal/domain`
- `*` for exactly one segment
- `**` for zero or more segments
- `{context}` for one captured segment with a lower-kebab capture name.

The root has zero path segments. `**` matches it, while `*` and captures require
one segment and do not. `foo/**` still matches `foo` and its descendants. The
root is a normal first-party source unit and project target, not an automatic
allow. A `.` component and a `**` component overlap at the root: ordinary
source-rule priority and tie handling apply, and target matching stays additive.
No exact-selector priority is granted, so a broad existing rule may now classify
the root.

Absolute paths, backslashes, `..` segments, a `.` inside a longer selector such
as `./x` or `x/.`, partial globs, character classes, negation, and duplicate
captures are invalid.

### Exact import components {#exact-import-components}

```yaml
components:
  postgres-driver:
    imports:
      exact: github.com/jackc/pgx/v5
```

An `imports.exact` component names one direct external import identifier. It is
a target classifier only: it cannot be a rule source or exception source, and
it is never a first-party path target. It can appear in a rule's
`allow.components` to classify that external import. Exact imports have no glob,
prefix, or transitive meaning, and one identifier may belong to only one
component. Approving `example.com/lib` never approves `example.com/lib/sub`.

## Rules {#rules}

A rule selects the policy for source units in one path component.

```yaml
rules:
  - id: domain-is-pure
    from: domain
    priority: 10
    kind: standard
    allow:
      components:
        - same: domain
      kinds:
        - standard-library
```

| Field      | Required | Meaning                                                         |
| ---------- | -------- | --------------------------------------------------------------- |
| `id`       | yes      | Unique lower-kebab rule identifier.                             |
| `from`     | yes      | Existing path component that owns the rule.                     |
| `priority` | no       | Non-negative integer, default `0`.                              |
| `kind`     | no       | `standard`, `composition`, or `technical`. Default `standard`.  |
| `allow`    | yes      | Object with optional `components`, `capabilities`, and `kinds`. |

### Source selection {#source-selection}

A source unit may match several path components. Valado selects the unique
highest-priority rule among those components. A tie between top-priority rules
is not guessed: it is an `invalid-policy` finding.

A source unit with no selected rule produces `unclassified-first-party-unit`.
`valado check` reports it as a violation. `valado config check` reports it as
`invalid-policy`. Configure a rule for every component that owns source code.

### Allow targets {#allow-targets}

`allow.components` accepts:

- a component name, which matches that component's declared target
- `{same: name}`, which must name the rule's own source component
- `"*"`, only in a `composition` or `technical` rule. It expands to declared
  path components only, never to `imports.exact` components.

Allow entries are additive. An edge is allowed when its target matches at least
one allow entry and the kind filter permits its dependency kind.

### Dependency kinds {#dependency-kinds}

`allow.kinds` filters `project`, `external`, and `standard-library` edges:

- a project dependency must resolve to a logical target unit that matches a
  declared path component
- an external dependency is classified only by a matching `imports.exact`
  component
- standard-library imports need no component, but they are allowed only when
  `standard-library` appears in `kinds`.

When `kinds` is omitted or empty, project and external dependencies are not
kind-filtered. Standard-library imports are still not allowed. Add
`standard-library` explicitly when a rule should permit them.

A project target with no declared component produces
`unclassified-first-party-target`: a violation in `check` and `invalid-policy`
in `config check`. In `check`, an external import with no matching exact
component is denied, not unclassified.

### Rule kinds {#rule-kinds}

`standard` rules describe ordinary permission. `composition` and `technical`
rules exist to make the `"*"` all-first-party target explicit. A standard rule
using `"*"` is invalid policy.

## Contexts {#contexts}

A `{context}` segment captures the observed value from the winning source
component's matching selector.

```yaml
components:
  accounts:
    paths:
      - internal/accounts/{context}/domain
contexts:
  - accounts
  - billing
```

The `contexts` key is binary:

- absent: inference mode. Observed values are reported, never treated as
  undeclared
- present: a non-empty declaration list is authoritative and compared exactly,
  including case.

In declared mode, an observed value not in the declaration list produces
`undeclared-context`: a violation in `check` and `invalid-policy` in
`config check`. A declared value that is not observed is dormant and valid.
Declared contexts require at least one path selector carrying a `{context}`
capture. Context values must be safe single path segments. The adapter preserves
the observed case and value.

## Capabilities {#capabilities}

A capability grants a rule direct use of a documented subset of one target
component's Go API. It is narrower than allowing the package.

```yaml
components:
  domain:
    paths:
      - internal/domain
  utilities:
    paths:
      - internal/utilities
capabilities:
  domain-utility-functions:
    target: utilities
    go:
      package: example.com/service/internal/utilities
      functions:
        - IsAlphaNumeric
        - MillisToTime
    reason: Required deterministic value transformations in domain code.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: domain-is-pure
    from: domain
    allow:
      components:
        - same: domain
      capabilities:
        - domain-utility-functions
      kinds:
        - standard-library
```

A capability requires:

- an existing target component
- the exact canonical import path of exactly one package selected from that
  component in the selected build context
- one or more exact exported package-level function names
- non-empty `reason`, `owner`, and `reference` text.

Types, methods, variables, and constants are not admitted. Wildcards are not
allowed. A rule that names a capability must not also broadly allow the
capability's target component, including through `"*"`. That shadowing is
invalid policy.

For an edge whose dependency is the capability package, the verdict is decided
by recorded direct uses, not by ordinary component permission:

- at least one direct reference to a declared function is required
- every recorded reference from that source unit to the package must be a
  declared package-level function
- a blank import, an undeclared function, or a non-function member denies the
  edge
- an exception does not replace a capability decision.

`config check` verifies package identity, target membership, and member
existence. A definite mismatch is `invalid-policy`. Unresolved source or type
evidence remains `incomplete`. The Go adapter advertises capability resolution
in v1. A capability grants the caller's direct use. It says nothing about the
target package's own closure or implementation.

## Exceptions {#exceptions}

An exception is a temporary exact direct-dependency deviation.

```yaml
exceptions:
  - id: legacy-import
    source: infrastructure
    dependency: example.com/legacy/client
    reason: Migration in progress.
    owner: platform-team
    reference: ARCH-456
    expires_on: 2026-12-31
```

All fields are required. `expires_on` is a UTC calendar date. The exception is
active through that date and becomes invalid policy at `00:00:00Z` on the
following day. Exceptions are exact: no wildcards, groups, or transitive
meaning. An exception can allow an otherwise denied ordinary edge. It does not
apply to a capability-governed edge.

## Limits and policy hash {#limits-and-policy-hash}

`limits.max_findings` is required, positive, and at most `1000000`. It bounds
retained findings and report context and unit lists. Counts in `summary` remain
exact, and `summary.truncated` is `true` when any bounded list omits entries.

`policyHash` is a SHA-256 of the canonical semantic policy projection. Comments,
YAML key order, equivalent quoting, source locations, and an omitted versus
explicit `standard` kind do not change it. Rule kind, targets, reasons, owners,
references, expiry, contexts, allowed kinds, capabilities, exceptions, and the
finding limit do change it.

## Go adapter scope {#go-adapter-scope}

Language adapters supply evidence to the language-independent policy core. The
Go adapter uses this analysis contract:

- it analyzes direct imports in packages selected from the root `go.mod` or
  `go.work` build context, including test variants
- a Go package at the selected repository root is the logical unit and project
  target `.`, while its files keep ordinary locations such as `root.go`
- it resolves local replacements and workspaces only when they remain inside
  the repository root
- it runs with `GOPROXY=off`, `GOSUMDB=off`, `GOENV=off`, empty `GOFLAGS`, and
  `GOTOOLCHAIN=local`. A local Go toolchain must be available
- it does not analyze transitive dependencies
- cgo imports are reported as incomplete
- a nonempty repository with no root `go.mod` or `go.work` returns
  `root-module-missing` as incomplete, including repositories whose source is
  not Go
- the one empty-repository exception accepts only empty directories, the
  selected policy file, and root Git metadata (`.git` directory or gitfile)
  symlinks or any other entry fail closed.

A pass means the selected Go build context conforms to the declared policy. It
does not claim that unsupported-language source was analyzed.

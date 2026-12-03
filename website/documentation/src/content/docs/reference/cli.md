---
title: CLI and results
description: Exact commands, root resolution, result envelopes and exit statuses.
---

Valado is an architectural-policy CLI with a language-independent policy core and analysis adapters.
Go is built in. TypeScript uses an optional external adapter.
It reports policy results and exits with a status that scripts can use. The engine evaluates
declared permissions. Repository settings determine whether the result blocks a merge. Valado
does not modify source or configure repository protections.

## Install {#install}

[Install Valado with cURL or Homebrew](/guides/installation/). Examples assume the `valado` command
is on your `PATH`. The analysis adapter relies on its local toolchain and dependency evidence.

## Invocation {#invocation}

```text
valado init [root] --adapter go|typescript [--config <file>]
valado config check [root] [--config <file>] [--format text|json]
valado check [root] [--config <file>] [--format text|json]
valado explain <finding-id> [root] [--config <file>] [--format text|json]
valado policy diff <base-root> <candidate-root> [--base-config <file>] \
  [--candidate-config <file>] [--format text|json]
```

`--format` defaults to `text`. Only `text` and `json` are accepted.
`--config` defaults to `valado.yaml` at the selected root.

## Adapter and project selection {#adapter-and-project-selection}

Init requires an explicit adapter and stores it in `analysis.adapter`. Normal analysis commands
read that selection. An explicit `--adapter go` or `--adapter typescript` overrides it for that
invocation. If `analysis` is omitted, Go is used. Valado does not infer the language.

TypeScript uses the root `tsconfig.json` and its supported references by default. Repeatable
`--project <file>` replaces that default with explicit project contexts. Paths resolve from the
selected root. Go does not accept the TypeScript project selector. No `projects` array belongs in
the manifest. See the [TypeScript contract](/adapters/typescript/#choose-compiler-contexts).

Adapter selection determines source evidence. It does not grant dependencies or make the policy
engine infer compiler behavior. Use consistent adapter/project contexts for checks and policy
comparisons. Missing or incompatible adapters do not trigger downloads or fallback to another
language.

## Root and config resolution {#root-and-config-resolution}

- With an explicit `[root]`, Valado resolves that directory canonically. A
  relative `--config` resolves from the root. An absolute `--config` is accepted
  only when it resolves inside the root.
- Without `[root]`, Valado starts at the process working directory. If
  `--config` is set, its parent directory is the starting point. If a `.git`
  marker exists at or above that start, Valado uses the Git worktree top level
  as the root. Otherwise the start directory is the root.
- Config containment is checked after symlink resolution. For read commands, a
  missing config is `invalid-policy` and a path outside the root is
  `incomplete`. `init` creates a missing config when its parent exists and stays
  contained. An outside path or missing parent is an invalid invocation.
- Invalid argument counts, unsupported formats, and empty roots where a root is
  required are invalid invocations.

Because root discovery walks to the Git worktree top level, run the examples
with an explicit root (`valado check .`) when the example directory sits inside
a larger repository.

## Exit status {#exit-status}

| Status | Meaning                                                                                                                                       |
| ------ | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `0`    | Completed success: a policy pass, a completed policy comparison (even when non-equivalent), or a created `init` file.                         |
| `1`    | Completed non-pass policy result: `violation`, `incomplete`, or `invalid-policy`, including an unobserved explain ID or a non-pass diff side. |
| `2`    | Invalid invocation, unsupported format, malformed finding ID, any `init` target or destination failure, or CLI execution/output failure.      |

On status `2`, the CLI writes a short safe message to standard error, such as
`valado: invalid invocation`. It does not print a result envelope.

## Output formats {#output-formats}

Text is for people. It is not a machine contract and may change.

JSON is the machine contract. It is RFC 8785 canonical JSON with one trailing
newline. Field order is canonicalized, so it is not source order. Every JSON
envelope has `apiVersion`, `kind`, `result`, `summary`, and `findings`. Arrays
are always present as arrays. `policyHash`, `config`, `report`, `equivalent`,
`explanation`, and change fragments are omitted when unavailable.

Analysis results (`config check`, `check`, and `explain`) use these exact-count summary fields.
`PolicyDiffResult` instead uses `summary.changes` and `summary.truncated`.

| Field           | Meaning                                                 |
| --------------- | ------------------------------------------------------- |
| `units`         | Distinct analyzed first-party source units.             |
| `edges`         | Distinct direct dependency edges.                       |
| `violations`    | Policy violations counted before truncation.            |
| `incomplete`    | Incomplete-evidence findings counted before truncation. |
| `invalidPolicy` | Invalid-policy findings counted before truncation.      |
| `truncated`     | True when a retained list omits entries.                |

Repository paths in output are repository-relative. The selected repository
root is the logical unit `.` when it is an analyzed package or project target
it may appear in unit counts, component coverage, overlaps, findings, and
explain target evidence. A file location never uses `.`, and output never
contains an absolute path, environment value, raw parser text, or accepted
dependency-edge trace.

## `init` {#init}

`valado init [root] --adapter go|typescript [--config <file>]` creates one starter policy file with
exclusive creation. The parent directory must already exist and stay inside the
root. An existing file, including a symlink, is never overwritten. `init`
creates no CI, ownership, provider, or branch artifacts.

`init` checks that the selected adapter is available and ready before writing. If it is missing
or incompatible, the destination stays untouched. Install the adapter separately.

The [starter](/reference/policy/#manifest-location-and-schema-pin) records `analysis.adapter`.
Edit its components and rules before checking an existing codebase. Initialization can prepare
an empty directory, but does not analyze the project.

## `config check` {#config-check}

`valado config check` validates the policy, adapter compatibility, and policy
applicability. It does not evaluate ordinary allowed or denied dependency
edges, so its `result` is `pass`, `incomplete`, or `invalid-policy`, never
`violation`.

A completed, diagnostic-free analysis includes a `report` with applicability
evidence. The report is also present when applicability or capability findings
make the result `invalid-policy`.

| Field        | Meaning                                                                                                                                   |
| ------------ | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `components` | Declared components in name order, with kind, source and target unit counts, exact-import match count, and selected top rule when unique. |
| `overlaps`   | Source units matching more than one path component, with their component names.                                                           |
| `contexts`   | `inferred` or `declared` mode with exact counts and bounded value lists.                                                                  |
| `coverage`   | Unclassified source units, unclassified project target units, and cross-component top-priority ties.                                      |

A pass means the policy is valid and compatible with the selected adapter. It
does not mean that source dependencies conform to the policy.

## `check` {#check}

`valado check` evaluates verified direct dependencies against the compiled
policy. Its `result` is `pass`, `violation`, `incomplete`, or `invalid-policy`.
Precedence is `invalid-policy`, then `incomplete`, then `violation`.

Findings carry an `id` only after semantic compilation. The ID is `f1_`
followed by 64 lowercase hexadecimal characters. Findings are deduplicated by
ID and sorted by ID. Pre-compilation target or manifest failures and
adapter-description failures have no ID.

A finding can carry these fields:

| Field        | Meaning                                                          |
| ------------ | ---------------------------------------------------------------- |
| `state`      | Finding state.                                                   |
| `code`       | Stable lower-kebab machine code.                                 |
| `message`    | Fixed safe message.                                              |
| `location`   | Repository-relative path with positive line and optional column. |
| `source`     | `unit` and/or `component`.                                       |
| `dependency` | `id` and `kind` (`project`, `external`, or `standard-library`).  |
| `rule`       | Selected rule ID.                                                |
| `capability` | Capability name when one governed the edge.                      |
| `context`    | Observed context value when relevant.                            |

A pass has an empty `findings` array and no accepted-edge trace.

## `explain` {#explain}

`valado explain <finding-id> [root] --config <file>` parses the ID before target
resolution, then reruns the same full `check` analysis. The ID never narrows the
analyzed files, packages, edges, or adapter scope, and no saved result is used.

- Malformed IDs, bad argument counts, and unsupported formats exit `2`.
- A completed run with the observed finding returns `violation`, one finding,
  and an `explanation` object.
- A completed run without the finding returns `incomplete` with the fixed
  `finding-not-observed` finding and exits `1`.
- A blocked run preserves `invalid-policy` or `incomplete` with its retained
  blocking evidence. Explain never claims a stale finding passed.

The `explanation` object contains safe facts from the same evaluator decision:

| Field      | Meaning                                                                                                      |
| ---------- | ------------------------------------------------------------------------------------------------------------ |
| `source`   | Source unit, matching components, and context value/mode/declaration membership when applicable.             |
| `rule`     | Rule ID, source component, priority, kind, allowed target descriptions, and allowed kinds.                   |
| `target`   | Project target unit when present, dependency kind, and matching components.                                  |
| `decision` | `allowed`, `denied`, or `unclassified-target`, plus capability or active-exception evidence when applicable. |

Capability and exception reason, owner, and reference text is never emitted.

## `policy diff` {#policy-diff}

`valado policy diff <base-root> <candidate-root>` requires exactly two nonempty
explicit roots. `--base-config` resolves from the base root and
`--candidate-config` from the candidate root. Each defaults to `valado.yaml` and
must remain contained.

The command never invokes Git, compares source code, or compares raw YAML bytes.
It validates each side through the same pipeline as `config check`, then
compares semantic policies. Comments and key ordering are irrelevant.

A completed comparison has `result: "pass"`, both policy hashes, and
`equivalent`. It exits `0` even when `equivalent` is `false`. A non-pass side
produces `invalid-policy` or `incomplete` with side-labeled findings, no
`equivalent`, and `changes: []`. Precedence is `invalid-policy`, then
`incomplete`. A non-pass diff exits `1`.

Changes use these entity names: `limits`, `contexts`, `component`, `rule`,
`allow-entry`, `capability`, `exception`. Each change has `action` (`added`,
`removed`, or `changed`), `entity`, `identity`, and only the applicable
`before`/`after` safe fragment. Capability and exception reason, owner, and
reference text appears only as SHA-256 fingerprints.

## Worked example: `examples/go` {#worked-example-examplesgo}

The example has one deliberate violation. From the repository root:

```sh
cd examples/go
valado config check .
```

```text
config check: pass
config: valado.yaml
policy: 6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28
summary: units=3 edges=4 violations=0 incomplete=0 invalid-policy=0 truncated=false
report:
  components:
  - domain kind=paths source-units=1 target-units=1 import-matches=0 selected-rule=domain-is-pure
  - infrastructure kind=paths source-units=1 target-units=0 import-matches=0 selected-rule=infrastructure-uses-declared-components
  - platform kind=paths source-units=1 target-units=1 import-matches=0 selected-rule=platform-is-pure
  overlaps: count=0
  contexts: mode=inferred inferred-count=0 inferred=[] declared-count=0 declared=[] observed-count=0 observed=[] dormant-count=0 dormant=[] undeclared-count=0 undeclared=[]
  coverage:
    unclassified-source-units: count=0 units=[]
    unclassified-target-units: count=0 units=[]
    tied-source-units: count=0 units=[]
findings: none
```

```sh
valado check .
```

```text
check: violation
config: valado.yaml
policy: 6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28
summary: units=3 edges=4 violations=1 incomplete=0 invalid-policy=0 truncated=false
findings:
- violation dependency-not-allowed: the dependency is not allowed
  id: f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e
  source: internal/domain (domain)
  dependency: example.com/valado-example/internal/platform (project)
  rule: domain-is-pure
  at internal/domain/order.go:7
```

The canonical JSON form of the same result is:

```json
{
  "apiVersion": "valado.soulcodex.link/v1alpha1",
  "config": { "path": "valado.yaml" },
  "findings": [
    {
      "code": "dependency-not-allowed",
      "dependency": {
        "id": "example.com/valado-example/internal/platform",
        "kind": "project"
      },
      "id": "f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e",
      "location": { "line": 7, "path": "internal/domain/order.go" },
      "message": "the dependency is not allowed",
      "rule": "domain-is-pure",
      "source": { "component": "domain", "unit": "internal/domain" },
      "state": "violation"
    }
  ],
  "kind": "CheckResult",
  "policyHash": "6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28",
  "result": "violation",
  "summary": {
    "edges": 4,
    "incomplete": 0,
    "invalidPolicy": 0,
    "truncated": false,
    "units": 3,
    "violations": 1
  }
}
```

```sh
valado explain f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e .
```

```text
explain: violation
config: valado.yaml
policy: 6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28
summary: units=3 edges=4 violations=1 incomplete=0 invalid-policy=0 truncated=false
findings:
- violation dependency-not-allowed: the dependency is not allowed
  id: f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e
  source: internal/domain (domain)
  dependency: example.com/valado-example/internal/platform (project)
  rule: domain-is-pure
  at internal/domain/order.go:7
explanation:
  source: internal/domain components=[domain]
  rule: domain-is-pure component=domain priority=0 kind=standard allowed-targets=[same(domain)] allowed-kinds=[standard-library]
  target: internal/platform kind=project components=[platform]
  decision: denied
```

The example also carries `valado-relaxed.yaml`, which allows `domain` to use
`platform`. Compare the two policies from the same explicit root:

```sh
valado policy diff . . --base-config valado.yaml \
  --candidate-config valado-relaxed.yaml
```

```text
policy diff: pass
equivalent: false
base: 6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28
candidate: 09884a30794555bd377953edb549fa08c8ddbb91f1a7103501f929f221d758c0
summary: changes=2 truncated=false
changes:
- added allow-entry domain-is-pure/component/platform
  after: allow-entry target=component(platform)
- added allow-entry domain-is-pure/kind/project
  after: allow-entry kind=project
findings: none
```

`check` with `--config valado-relaxed.yaml` passes with
`units=3 edges=4 violations=0`.

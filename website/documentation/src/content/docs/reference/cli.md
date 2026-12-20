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

```text kind="code" title="Command syntax"
valado init [root] [--config <file>] [--hooks]
valado config check [root] [--config <file>] [--format text|json]
valado check [root] [--config <file>] [--format text|json]
valado explain <finding-id> [root] [--config <file>] [--format text|json]
valado policy diff <base-root> <candidate-root> [--base-config <file>] \
  [--candidate-config <file>] [--format text|json]
valado guard [root] --base <commit> (--candidate <commit> | --staged)
valado hooks setup [root] --base <commit> [--yes]
valado hooks check --receipt-sha256 <digest> [--format text|json]
valado hooks remove [root] [--yes]
```

`--format` defaults to `text`. Only `text` and `json` are accepted.
`--config` defaults to `valado.yaml` at the selected root.

## Adapter and project selection {#adapter-and-project-selection}

`config check`, `check`, `explain`, `policy diff`, `guard` and `hooks setup` accept `--adapter go`
or `--adapter typescript` for that invocation. Go is the default. Repeat the same selection on each
command. Valado does not infer the language or store adapter selection in the policy. `init` accepts
neither `--adapter` nor `--project`.

TypeScript uses the root `tsconfig.json` and its supported references by default. Repeatable
`--project <file>` replaces that default with explicit project contexts. Paths resolve from the
selected root. Go does not accept the TypeScript project selector. No `projects` array belongs in
the manifest. See the [TypeScript contract](/adapters/typescript/#choose-compiler-contexts).

Adapter selection determines source evidence. It does not grant dependencies or make the policy
engine infer compiler behavior. Use consistent adapter/project contexts for checks and policy
comparisons. Missing or incompatible adapters do not trigger downloads or fallback to another
language.

## Root and config resolution {#root-and-config-resolution}

These rules describe `init`, `config check`, `check` and `explain`. `policy diff` uses two
explicit roots. Guard and managed hooks additionally require the Git worktree top level.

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

For `init`, `config check`, `check`, `explain` and `policy diff`:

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
newline. Field order is canonicalized, so it is not source order. Analysis and policy-diff
envelopes have `apiVersion`, `kind`, `result`, `summary`, and `findings`. Arrays
are always present as arrays. `policyHash`, `config`, `report`, `equivalent`,
`explanation`, and change fragments are omitted when unavailable.

Analysis results (`config check`, `check`, and `explain`) use these exact-count summary fields.
`PolicyDiffResult` instead uses `summary.changes` and `summary.truncated`.
`GuardResult` has its own fields below and no top-level `summary`.

| Field           | Meaning                                                 |
| --------------- | ------------------------------------------------------- |
| `units`         | Distinct analyzed first-party source units.             |
| `edges`         | Distinct direct dependency edges.                       |
| `violations`    | Policy violations counted before truncation.            |
| `incomplete`    | Incomplete-evidence findings counted before truncation. |
| `invalidPolicy` | Invalid-policy findings counted before truncation.      |
| `truncated`     | True when a retained list omits entries.                |

Repository paths in output are repository-relative. The selected repository
root is the logical unit `.` when it is an analyzed package or project target.
It may appear in unit counts, component coverage, overlaps, findings, and
explain target evidence. A file location never uses `.`, and output never
contains an absolute path, environment value, raw parser text, or accepted
dependency-edge trace.

## `init` {#init}

`valado init [root] [--config <file>]` creates one generic starter policy file with
exclusive creation. The parent directory must already exist and stay inside the
root. An existing file, including a symlink, is never overwritten. `init`
creates no CI, ownership, provider, or branch artifacts.

`init` does not discover or validate an adapter. Edit the
[starter](/reference/policy/#manifest-location-and-schema-pin) to declare components and rules,
then run analysis with the intended adapter. `config check` and `check` verify adapter readiness.
Initialization can prepare an empty directory, but does not analyze the project.
`--hooks` prints guidance about deferred setup. It never enrolls a hook.

## `config check` {#config-check}

`valado config check` validates the policy, adapter compatibility, and policy
applicability. It does not evaluate ordinary allowed or denied dependency
edges, so its `result` is `pass`, `incomplete`, or `invalid-policy`, never
`violation`.

A completed, diagnostic-free analysis includes a `report` with applicability
evidence. The report is also present when applicability or capability findings
make the result `invalid-policy`.

| Field        | Meaning                                                                                                                                 |
| ------------ | --------------------------------------------------------------------------------------------------------------------------------------- |
| `components` | Declared components in name order, with kind, source and target unit counts, exact-import match count, and the source rule when unique. |
| `overlaps`   | Source units matching more than one path component, with their component names.                                                         |
| `contexts`   | `inferred` or `declared` mode with exact counts and bounded value lists.                                                                |
| `coverage`   | Unclassified source units, unclassified project target units, and source units with multiple applicable rules.                          |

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
| `rule`     | Rule ID, source component, kind, allowed target descriptions, and allowed kinds.                             |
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

## `guard` {#guard}

`valado guard [root] --base <commit> (--candidate <commit> | --staged)` compares an approved
baseline with the complete committed candidate or caller's staged index. The root must be the
canonical Git worktree top level. Both commit arguments must be full object IDs, with required
objects and baseline ancestry already available locally. Checking does not fetch.

Use the same selected adapter, projects and contained `--config` on both snapshots.
Repeat `--control <file>` for concrete repository-relative caller or invocation controls.
The caller must supply trusted identities and controls. Candidate content cannot approve itself
or choose a weaker baseline.

Go requires all four expected native context flags: `--go-version`, `--goos`, `--goarch` and
`--cgo` (`0` or `1`). These describe the real supported native job, not cross-compilation settings.
TypeScript uses installed compatible adapter context and rejects Go-only flags.
See [complete invocations](/guides/workflow/#check-the-submitted-revision-in-ci).

| Classification    | Meaning                                                              |
| ----------------- | -------------------------------------------------------------------- |
| `implementation`  | Equivalent policy and unchanged reached controls.                    |
| `policy-proposal` | Semantic policy change with only the selected policy path changed.   |
| `control-change`  | Equivalent policy with changed reached checking controls.            |
| `mixed-change`    | Semantic policy change plus any other changed path. Always non-pass. |
| `unknown`         | Required facts are missing. Cannot establish readiness.              |

Classification uses the cumulative baseline-to-candidate change. Separate commits do not split a
mixed change. A candidate check can pass under a weakened policy while guard rejects the pair.
Comments and YAML formatting alone do not change policy meaning.

`GuardResult` includes `apiVersion`, `kind`, `result`, `findings`, snapshot identities (`base`,
`candidate`), `classification`, `context`, `paths`, `policy`, `controls`, and `candidateImpact`
when available. Its decision fields are:

| Field                | Meaning                                                                                                  |
| -------------------- | -------------------------------------------------------------------------------------------------------- |
| `technicalReady`     | Verified context, valid baseline, fully passing candidate and no mixed rejection.                        |
| `proposalReviewable` | Strictly compiled policy-only proposal with complete current-code impact. It may still fail conformance. |
| `reviewRequired`     | Policy or control governance requires independent review. It does not record approval.                   |

Exit **0** means technical readiness. A ready policy-only proposal can exit **0** with
`reviewRequired: true`. Exit **1** retains mixed, invalid, failing or incomplete results.
A complete future policy proposal may be reviewable at exit **1** without being ready to adopt.
Invocation, output or unrecoverable execution failures exit **2**. There is no approval-specific
exit status. None of these fields proves human approval or mandatory CI.

## Managed hooks {#managed-hooks}

`hooks setup` accepts `--base`, `--config`, `--adapter`, TypeScript `--project`, repeatable
`--control`, and `--yes`. It validates the committed ancestor baseline and selected policy,
discloses scope, then requires confirmation or `--yes`. Noninteractive setup without consent writes
nothing. The shared default hooks directory applies to every linked worktree. Setup refuses existing
foreign hooks, configured native hooks and `core.hooksPath` overrides.

The generated launcher runs `hooks check --receipt-sha256 <digest>`. Replay validates the exact
managed receipt and executable, then checks the complete staged index with the fixed baseline,
policy and analysis context. It accepts no replacement baseline, adapter or project selection.
Unstaged edits do not become candidate evidence.

`hooks remove [root]` also requires confirmation or `--yes` and removes only the exact unchanged
Valado-owned pair. Missing state is idempotent. Foreign, partial or changed state is refused.
Managed hooks remain bypassable local feedback. See [workflow ownership](/guides/workflow/).

## Worked example: `examples/go` {#worked-example-examplesgo}

From the checkout root:

```sh kind="commands"
valado config check examples/go
valado check examples/go --format json
```

The policy is valid, but `domain` deliberately imports `platform`. Configuration checking passes.
Dependency checking reports one violation and exits **1**. Follow the
[full output, explanation and code repair](/guides/findings/), then
[compare the relaxed policy](/guides/policy-diff/).

---
title: Put checks in the workflow
description: Check exact changes against a trusted baseline, use managed local hooks and require independent CI and review.
sidebar:
  label: Workflow and CI
---

## Give the agent a concrete task {#give-the-agent-a-concrete-task}

Include the policy and require a check after the change. This example selects Go:

```text kind="code" title="Agent instructions"
Implement the requested change within the declared architectural boundaries.
Run valado config check . --adapter go and valado check . --adapter go.
Use findings to repair the implementation.
Report an architectural conflict instead of weakening permissions to obtain a pass.
Submit a policy-only proposal for independent review when the architecture must change.
Report the result and any incomplete analysis.
```

For TypeScript, use `--adapter typescript` and the same project selection on every command.
Instructions communicate intent. Independent checking must establish what actually ran against the
submitted revision. The optional [policy skill](/guides/agent-skill/) helps an agent create and
review policy.

## Use a local Git hook for early feedback {#use-a-local-git-hook-for-early-feedback}

From the Git worktree top level, choose an approved committed ancestor as `APPROVED_BASE`. Set that
variable to its full commit object ID from your reviewed repository history. Setup validates the
policy in that baseline and captures the selected analysis context:

```sh kind="commands"
valado hooks setup . --base "$APPROVED_BASE" --adapter go
```

For a TypeScript repository with a root tsconfig, use this alternative:

```sh kind="commands"
valado hooks setup . --base "$APPROVED_BASE" --adapter typescript --project tsconfig.json
```

Setup discloses the baseline, policy, context and shared-directory scope before asking for consent.
Use `--yes` only when intentionally consenting to noninteractive setup. `valado init --hooks` only
explains deferred enrollment. It never installs hooks.

The shared default hooks directory affects all linked worktrees. Setup refuses a foreign
pre-commit hook, configured native hooks or a `core.hooksPath` override. It preserves those hooks
and Git configuration.

The generated launcher supplies the exact receipt digest to `hooks check`. Replay checks the
complete staged index with the receipt's fixed baseline, policy, adapter and context. It ignores
unstaged edits and accepts no replacement baseline or project flags. A compatible TypeScript
installation must remain available. Tool compatibility changes require deliberate removal and
re-enrollment. Changed or ambiguous managed files are refused and need operator review. There is
no automatic repair or baseline advancement.

Remove the exact unchanged managed pair with consent:

```sh kind="commands"
valado hooks remove .
```

Local submission can admit a complete reviewable policy-only proposal for discussion even when it is
not ready to adopt. Mixed or incomplete results remain blocked. Hooks can be disabled or bypassed,
so they provide early feedback alongside independent CI.

## Check the submitted revision in CI {#check-the-submitted-revision-in-ci}

Prepare a trusted compatible checker and the [Go](/adapters/go/#prepare-local-evidence) or
[TypeScript](/adapters/typescript/#prepare-source-inputs) inputs before checking. Run guard from the
canonical Git worktree top level. Both snapshots use the same adapter, policy and project selection.

The commands below are CI templates. Trusted job configuration must supply:

- `APPROVED_BASE`: the full commit object ID of the independently approved baseline.
- `CANDIDATE_COMMIT`: the full commit object ID of the exact revision being evaluated.
- `CHECK_CONTROL`: an existing repository-relative pipeline or invocation control file. Repeat
  `--control` for additional actual controls.
- For Go, `EXPECTED_GO_VERSION`, `EXPECTED_GOOS`, `EXPECTED_GOARCH` and `EXPECTED_CGO`: the pinned
  native job context, with CGO represented as `0` or `1`.

A branch name, provider diff-base or candidate-selected value is not automatically an approved
baseline. Both commits and ancestry must already be available locally. Guard does not fetch,
install dependencies or advance the baseline.

For Go:

```sh kind="commands"
valado guard . --base "$APPROVED_BASE" --candidate "$CANDIDATE_COMMIT" \
  --adapter go --config valado.yaml --control "$CHECK_CONTROL" \
  --go-version "$EXPECTED_GO_VERSION" --goos "$EXPECTED_GOOS" \
  --goarch "$EXPECTED_GOARCH" --cgo "$EXPECTED_CGO" --format json
```

The expected Go values describe the real supported native job. They do not request
cross-compilation. For TypeScript with a root tsconfig:

```sh kind="commands"
valado guard . --base "$APPROVED_BASE" --candidate "$CANDIDATE_COMMIT" \
  --adapter typescript --project tsconfig.json --config valado.yaml \
  --control "$CHECK_CONTROL" --format json
```

Select the repository's actual projects if they differ. TypeScript rejects Go-only flags.
Use `--staged` instead of `--candidate` for an exact local index comparison with the same trusted
inputs.

Require the complete outcome on every applicable change and propagate nonzero statuses. A passing
candidate-only `check` cannot replace guard: a cumulative code change plus semantic policy weakening
is `mixed-change` and exits **1**, even when the candidate conforms to its weakened policy.

## Make enforcement a repository decision {#make-enforcement-a-repository-decision}

A failed job blocks adoption only when the repository independently requires that job on the
protected target and restricts applicable bypasses. Protect the baseline, checker invocation,
controls and policy review authority independently of candidate edits. Evaluate the exact revision
that will be adopted and require fresh results after changes.

The consumer owns CI configuration, required checks, protection rules, independent review and
credential separation. A local hook or successful CLI result proves none of those settings.
The coding agent must not gain policy approval merely by submitting a second proposal. Other tests,
code review and security checks still apply.

## Review policy changes as well {#review-policy-changes-as-well}

[Semantic policy comparison](/guides/policy-diff/) exposes changed permissions. A completed unequal
diff exits **0**, so inspect `equivalent` and `changes`. Guard also classifies policy and reached
control changes across complete snapshots.

A ready policy-only proposal can have `technicalReady: true`, `proposalReviewable: true`,
`reviewRequired: true` and exit **0**. It still needs independent architectural approval. A complete
nonconforming future proposal can be reviewable at exit **1**, but cannot be adopted as a passing
final state. No readiness or reviewability field records approval.

Start a policy-only proposal from the approved baseline with no implementation changes. Adopt only
passing states. When a move needs intermediate permissions, review a bounded policy-only bridge,
then a code-only move, then a policy-only tightening. If no safe sequence fits, return the
architectural decision to the owner. See the [guard reference](/reference/cli/#guard).

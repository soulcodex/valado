---
title: Put checks in the workflow
description: Use agent instructions, local Git feedback and required CI checks without confusing advice with enforcement.
sidebar:
  label: Workflow and CI
---

## Give the agent a concrete task {#give-the-agent-a-concrete-task}

Include the architectural policy and require a check after the change. This example selects Go:

```text
Implement the requested change within the declared architectural boundaries.
Run valado config check . --adapter go and valado check . --adapter go.
Use findings to repair the implementation.
Do not relax architectural permissions without a separate review.
Report the result and any incomplete analysis.
```

For TypeScript, use `--adapter typescript` on both commands and repeat the same explicit
`--project` selection locally and in CI.

Instructions communicate intent. They do not prove that the command ran or that the submitted
revision satisfies the policy.

The optional [policy skill](/guides/agent-skill/) helps your agent create and review the declared
policy.

## Use a local Git hook for early feedback {#use-a-local-git-hook-for-early-feedback}

A hook can run `valado check . --adapter go` before a commit. For TypeScript, use
`--adapter typescript` and the same project selection. Keep the binary available and run against the
intended repository root. The check result helps the developer repair a violation before review.

Local hooks can be missing, disabled or bypassed. They are feedback, not an independent merge
requirement.

## Check the submitted revision in CI {#check-the-submitted-revision-in-ci}

In the checked-out repository, prepare the same adapter and local inputs used for the local check.
For Go, run:

```sh
valado config check . --adapter go
valado check . --adapter go
```

Evaluate the submitted revision independently of the coding agent's report. Propagate nonzero exit
statuses. Do not hide `incomplete` or `invalid-policy` behind a successful job.

Prepare the project inputs required by [Go](/adapters/go/) or [TypeScript](/adapters/typescript/).
For TypeScript, use `--adapter typescript` and the same project selection on both commands.

## Make enforcement a repository decision {#make-enforcement-a-repository-decision}

A failed CI job blocks integration only when the repository requires that check on the protected
branch and applicable bypasses are restricted. Configure the required check to evaluate the revision
that will be merged.

Valado reports results. Repository protection controls merging. Other code review, tests and
security checks still apply.

## Review policy changes as well {#review-policy-changes-as-well}

Run [semantic policy comparison](/guides/policy-diff/) between the reviewed base and candidate
policies, using the same `--adapter` and `--project` selection as the check. A candidate can pass
after its permissions were relaxed. Its diff exits 0 when comparison
completes, so inspect `equivalent` and `changes` explicitly.

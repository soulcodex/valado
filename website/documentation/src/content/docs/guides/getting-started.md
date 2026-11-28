---
title: Run your first check
description: Create an architectural policy and check your repository with an installed Valado command.
sidebar:
  label: Get started
---

## Start with Valado installed {#check-installation}

[Install with cURL or Homebrew](/guides/installation/), then confirm that your terminal can run:

```sh
valado --version
```

The remaining commands run from your repository root. Language-specific analysis requirements,
including the local toolchain and dependency evidence, belong to the
[adapter contract](/adapters/go/).

For agent-assisted policy work, [set up the optional policy skill](/guides/agent-skill/).

## Create a policy {#create-a-policy}

```sh
valado init .
```

`init` creates a starter `valado.yaml` without overwriting an existing path. Open it and declare
your components and dependency permissions. The empty starter does not classify an existing
codebase. Use [your first policy](/guides/first-policy/) to understand the selectors and rule
decisions.

## Validate and check {#validate-and-check}

```sh
valado config check .
valado check .
```

`config check` validates the declaration against the selected source context. `check` evaluates
direct dependencies against that policy. Repair crossed boundaries and run the same check again.

A pass exits **0**. A policy violation, incomplete analysis or invalid policy exits **1**. An
invalid invocation exits **2**. [Read the findings](/guides/findings/#handle-every-result) before
deciding whether a change can proceed.

Use an explicit root when checking a project nested inside another Git repository. Without one,
discovery can select the outer worktree root.

## Follow a concrete example {#follow-a-concrete-example}

The walkthroughs use `examples/go` from the
[Valado repository](https://github.com/soulcodex/valado/tree/main/examples/go). Use that fixture
with your installed command. It deliberately imports `internal/platform` from `internal/domain`, so
`valado check examples/go` reports a violation rather than a pass.

Continue with [your first policy](/guides/first-policy/), or inspect the
[CLI reference](/reference/cli/) for exact resolution and exit behavior.

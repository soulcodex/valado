---
title: Run your first check
description: Build Valado from a checkout and verify the included example with a deliberate architectural violation.
sidebar:
  label: Get started
---

## Build from a checkout {#build-from-a-checkout}

You need access to a Valado source checkout and **Go 1.27.4**. From its root:

```sh
go build -o bin/valado ./cmd/valado
```

The binary is `bin/valado`. This guide uses it directly, so no `PATH` change is needed. Building can
download the CLI's Go dependencies. Subsequent analysis disables network-backed Go resolution and
needs dependencies available locally.

## Validate the example policy {#validate-the-example-policy}

From the same checkout root:

```sh
./bin/valado config check examples/go
```

Expected: `config check: pass`, exit **0**. The components and policy are applicable to the selected
Go build context. This does not mean its dependencies are allowed.

## Detect the crossed boundary {#detect-the-crossed-boundary}

```sh
./bin/valado check examples/go
```

Expected: `check: violation`, exit **1**. The example deliberately imports `internal/platform` from
`internal/domain`. Its `domain-is-pure` rule denies that dependency. The finding points to
`internal/domain/order.go:7`.

Exit 1 is the expected policy result here, not a failed installation.

## Start in your repository {#start-in-your-repository}

After putting the built binary on your `PATH`, run these commands from your repository:

```sh
valado init .
valado config check .
valado check .
```

`init` creates a starter `valado.yaml` without overwriting an existing path. Declare your components
and rules before checking a repository with source. The empty starter does not classify an existing
codebase.

Use an explicit root when checking an example nested inside another Git repository. Without one,
discovery can select the worktree root.

Continue with [your first policy](/guides/first-policy/). See [Go adapter scope](/adapters/go/) for
build-context requirements and [CLI reference](/reference/cli/) for resolution and exit details.

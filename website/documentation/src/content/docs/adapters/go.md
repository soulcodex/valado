---
title: Go adapter
description: Go analysis scope, local toolchain requirements, supported evidence and explicit limits.
sidebar:
  label: Go support
---

## Analysis scope {#analysis-scope}

The Go adapter supplies package and import evidence to the language-independent policy engine.

The adapter analyzes **direct imports** in packages selected from the repository root's `go.mod` or
`go.work`, including test variants. A Go package is a logical source unit. A package at the selected
root is `.`.

## Prepare local evidence {#prepare-local-evidence}

A local Go toolchain must be available. Local replacements and workspaces are accepted only inside
the selected repository root. Dependencies needed for analysis must be present locally.

The analyzer runs with:

```text
GOPROXY=off
GOSUMDB=off
GOENV=off
GOFLAGS=
GOTOOLCHAIN=local
```

These settings describe the analysis subprocess. They are not a request to change your machine's
global Go configuration. Analysis does not download modules or toolchains.

## Supported capability checks {#supported-capability-checks}

A capability can grant direct use of named exported package-level functions from one selected Go
package. `config check` validates package identity, component membership and member existence.

Types, methods, variables and constants are not supported capability members. Every recorded use
must satisfy the capability declaration. An ordinary exception does not override a
capability-governed decision.

## Explicit limits {#explicit-limits}

- Transitive dependencies are not analyzed.
- cgo imports produce incomplete evidence.
- A nonempty repository without a root `go.mod` or `go.work` returns `root-module-missing` as
  `incomplete`, including a repository in an unsupported language.
- A pass applies to the selected local build context, not every possible build configuration.
- The empty-repository exception accepts only empty directories, the selected policy and root Git
  metadata. Other entries and symlinks fail closed.

Policy validation checks the declaration. Source analysis checks dependency evidence. A validation
pass does not establish source conformance. Interpret an analysis result within this adapter's
scope and selected build context.

See [capability semantics](/reference/policy/#capabilities) and
[result handling](/guides/findings/#handle-every-result).

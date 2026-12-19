---
title: Go adapter
description: Check direct Go imports against your architectural policy, prepare dependencies and understand analysis limits.
sidebar:
  label: Go support
---

## Analysis scope {#analysis-scope}

Go support is included with Valado. Initialize a generic policy with `valado init .`.
Analysis commands use Go by default. Pass `--adapter go` to select it explicitly.

The Go adapter supplies package and import evidence to the language-independent policy engine.

The adapter analyzes **direct imports** in packages selected from the repository root's `go.mod` or
`go.work`, including test variants. A Go package is a logical source unit. A package at the selected
root is `.`. Policy component paths match package units, while finding locations name source
files. For example, `internal/domain` is the package and `internal/domain/order.go:7` is an import
location. The [complete Go policy](/guides/first-policy/) deliberately denies its project dependency
on `internal/platform`.

## Prepare local evidence {#prepare-local-evidence}

A local Go toolchain must be available. Local replacements and workspaces are accepted only inside
the selected repository root. Dependencies needed for analysis must be present locally. In the
[mixed layout](/guides/project-boundaries/#separate-policies), a root `go.work` selects `backend`.
Selecting `backend` as the analysis root instead uses its own `go.mod`. Policy location does not
change module discovery or component path coordinates.

Valado does not download modules or Go toolchains during analysis. It ignores user Go settings and
flags, including `GOFLAGS`, and uses its own controlled offline environment.

For [guard](/reference/cli/#guard), provide the actual expected native `--go-version`, `--goos`,
`--goarch` and `--cgo` (`0` or `1`). All four are required. The observed context must match. These
flags do not select a different build target.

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
  `incomplete` when Go is selected without that module/workspace evidence.
- A pass applies to the selected local build context, not every possible build configuration.
- The empty-repository exception accepts only empty directories, the selected policy and root Git
  metadata. Other entries and symlinks fail closed.

Policy validation checks the declaration. Source analysis checks dependency evidence. A validation
pass does not establish source conformance. Interpret an analysis result within this adapter's
scope and selected build context.

Checks evaluate direct `project`, `external` and `standard-library` dependencies under the same
policy model used by TypeScript. Each dependency needs its applicable permission. A mixed repository
requires [explicit checks for each adapter](/guides/project-boundaries/#separate-policies).

See [capability semantics](/reference/policy/#capabilities) and
[result handling](/guides/findings/#handle-every-result).

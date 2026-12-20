---
title: TypeScript adapter
description: Check architectural boundaries in TypeScript, TSX and Vue inline scripts, choose tsconfig projects and understand analysis limits.
sidebar:
  label: TypeScript support
---

## Select the adapter {#select-the-adapter}

[Install TypeScript support](/guides/installation/), then run:

```sh kind="commands"
valado init .
# Declare components and rules in valado.yaml.
valado config check . --adapter typescript
valado check . --adapter typescript
```

Pass `--adapter typescript` on every analysis command. Adapter selection is not stored in the
policy.

## Prepare your project {#prepare-source-inputs}

Provide source files, tsconfig files and the local packages and types needed to resolve imports.
Valado checks direct imports and re-exports, including type-only and unused imports. It resolves
aliases before checking the target against your architectural policy.

Each TypeScript, TSX or Vue single-file component source file is a policy source unit. Component
paths match files relative to the selected root. Finding locations identify that file and import
line. In Vue files, Valado checks imports in authored inline `<script>` and `<script setup>` blocks
and follows literal imports to project targets. The policy concepts are the same as Go, where
units are packages. A policy file's directory does not change these paths.

## Choose tsconfig projects {#choose-compiler-contexts}

By default, Valado uses `tsconfig.json` at the selected root and its supported project references.
To select other projects, repeat `--project`. For a separate repository that actually has
`frontend/tsconfig.json` and `backend/tsconfig.json`, select their union explicitly:

```sh kind="commands"
valado config check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
valado check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
```

Paths are relative to the selected root. Explicit projects replace the default selection.
If there is no root tsconfig, select a project explicitly. Valado does not guess nested project
locations. The [plain TypeScript fixture](/guides/project-boundaries/) instead has one root Bundler
tsconfig covering frontend, backend and shared files.

Bundler and NodeNext settings can resolve the same import differently. Choose the projects your
code uses. Selecting projects does not grant imports between them. Your policy controls permissions.

## Dependency categories {#dependency-evidence}

Valado distinguishes project, external and standard-library dependencies. An alias pointing to your
own source remains a project dependency and must be allowed by the policy. Each direct edge is
judged under the selected source rule, including imports used only for types. External dependencies
use package identity, so a resolved package subpath shares its package's authorization rather than
being authorized separately. Only direct imports are analyzed, not transitive dependencies.

[Guard and managed hooks](/guides/workflow/) use the same selected project union and compatible
installed adapter context. TypeScript guard rejects Go-only flags such as `--go-version` or `--cgo`.
Each invocation selects one adapter. Multiple policies do not combine Go and TypeScript into one
cross-language graph.

## Analysis limits {#analysis-limits}

- Unresolved imports can make analysis incomplete. Computed targets are outside coverage: they add
  no edge and do not alone make a check incomplete, and they are neither approved nor denied.
  Required supported imports and literals that fail to resolve, escape the root or use an
  unsupported form prevent a pass.
- A pass covers analyzed supported sources and static forms, not every file matched by a wildcard
  selector, every build configuration or generated or runtime graph. Unsupported Svelte files
  matched only by a wildcard selector are not analyzed and do not count as Svelte coverage.
- Vue support covers imports in authored inline `<script>` and `<script setup>` blocks, including
  dual-script files and literal imports of project targets. Template expressions, styles, custom
  blocks, preprocessing, auto-imports and compiler-generated imports are outside this profile.
  Each script is analyzed separately rather than modeling full Vue bindings; loader references
  that depend on another block's declarations are reported as unsupported. Svelte single-file
  components are not supported.
- Unsupported Vue script languages or attributes, external script `src`, and malformed or duplicate
  blocks produce a non-pass result instead of being skipped.
- TypeScript does not resolve capabilities. A shared manifest can declare Go capabilities that no
  rule applying to observed TypeScript source units references, such as capabilities used only by
  Go source rules. Whole-manifest validation and its `policyHash` still apply, and Go checks
  enforce Go capabilities. Any rule that applies to observed source units admitted by the
  TypeScript adapter, including Vue files, and references a capability is `invalid-policy` with
  `adapter-capability-unavailable`.
- A missing or incompatible adapter stops the check. Install or update TypeScript support before
  retrying.

A configuration pass establishes policy validity and applicability, not dependency conformance.
Run `check` to judge the edges.

Follow [frontend/backend boundaries](/guides/project-boundaries/) or
[shared UI boundaries in React](/guides/react-boundaries/) for concrete examples.

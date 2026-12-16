---
title: TypeScript adapter
description: Check architectural boundaries in TypeScript and TSX, choose tsconfig projects and understand analysis limits.
sidebar:
  label: TypeScript support
---

## Select the adapter {#select-the-adapter}

[Install TypeScript support](/guides/installation/), then run:

```sh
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

Each TypeScript or TSX source file is a policy source unit. Component paths match files.

## Choose tsconfig projects {#choose-compiler-contexts}

By default, Valado uses `tsconfig.json` at the selected root and its supported project references.
To select other projects, repeat `--project`:

```sh
valado config check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
valado check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
```

Paths are relative to the selected root. Explicit projects replace the default selection.
If there is no root tsconfig, select a project explicitly.

Bundler and NodeNext settings can resolve the same import differently. Choose the projects your
code uses. Selecting projects does not grant imports between them. Your policy controls permissions.

## Dependency categories {#dependency-evidence}

Valado distinguishes project, external and standard-library dependencies. An alias pointing to your
own source remains a project dependency and must be allowed by the policy.

## Analysis limits {#analysis-limits}

- Unresolved or computed imports can make analysis incomplete. They are not treated as allowed.
- A pass covers the selected projects, not every build configuration or generated file.
- TypeScript and TSX support does not include Vue or Svelte single-file components.
- Go-specific capability fields do not apply to TypeScript.
- A missing or incompatible adapter stops the check. Install or update TypeScript support before
  retrying.

Follow [frontend/backend boundaries](/guides/project-boundaries/) or
[shared UI boundaries in React](/guides/react-boundaries/) for concrete examples.

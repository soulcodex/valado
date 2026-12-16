---
title: One intent, explicit boundaries
description: Understand the policy core, adapter responsibilities and why architectural intent is separate from implementation language.
sidebar:
  label: Architectural policy
---

## What you declare {#what-you-declare}

An architectural policy names components and describes their allowed direct dependencies. It records
a decision such as “this component may depend on these components,” independently of the feature
currently being implemented.

Valado does not discover the intended architecture. You choose the component names, selectors,
permissions and explicit exceptions.

## What an adapter supplies {#what-an-adapter-supplies}

An adapter turns source code and its selected build context into source units, direct dependency
edges and supported evidence. The policy engine evaluates those facts against the compiled policy.

That separation keeps the policy core language-independent. Adapters own language parsing and build
tooling. The engine owns the evaluation of architectural permissions.

Go and TypeScript use the same policy model. Select the language on each analysis invocation with
`--adapter`. A tsconfig selects a TypeScript project. Your rules define which dependencies are
allowed.

## Declare intent once {#declare-intent-once}

Express components, dependency permissions and explicit exceptions through one policy model. Keep
those decisions when an implementation changes, then map its paths and identifiers to the same
architectural intent.

An adapter defines source-unit granularity and supported evidence. Review that contract when mapping
a codebase. Capability selectors can depend on the language, as in the
[Go API shape](/adapters/go/#supported-capability-checks). Reusing intent does not mean copying an
unchanged manifest into every project.

## Why a separate policy {#why-a-separate-policy}

- **Visible intent:** review a boundary independently of the code change.
- **Consistent evaluation:** use the same declared policy in local checks and CI.
- **Precise feedback:** identify the dependency, selected rule and source location for repair.
- **Visible evolution:** compare permission changes semantically rather than reading YAML formatting
  differences.

Architecture tests remain useful. Valado complements them with a standalone dependency policy and a
consistent result contract. It does not replace behavior tests or prove properties outside the
selected dependency evidence.

## A result has a scope {#a-result-has-a-scope}

`pass` means that the selected analysis completed and conforms to the declared policy. It is not a
claim about unsupported languages, transitive dependencies, every build configuration or the
correctness of the feature.

Read [the policy reference](/reference/policy/) for exact permissions and
the [Go](/adapters/go/) and [TypeScript](/adapters/typescript/) adapters for source units, build
contexts and evidence. [Frontend/backend boundaries](/guides/project-boundaries/) shows how one
policy keeps architectural permissions separate from multiple TypeScript contexts.

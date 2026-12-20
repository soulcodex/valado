---
title: Review changed permissions
description: Distinguish a code repair from a relaxed rule and compare validated semantic policies.
sidebar:
  label: Policy changes
---

## A passing check is not the whole decision {#a-passing-check-is-not-the-whole-decision}

The example's `valado-relaxed.yaml` adds two permissions to `domain-is-pure`: target component
`platform` and dependency kind `project`. The same code then passes:

```sh kind="commands"
valado check examples/go --config valado-relaxed.yaml
```

Expected: `pass`, exit **0**. No implementation repair happened. The policy changed.

## Compare policy meaning {#compare-policy-meaning}

Use consistent adapter and project contexts for the base and candidate. Analysis selection supplies
evidence. It does not add architectural permissions to the semantic policy comparison.

From the checkout root, with the original example source:

```sh kind="commands"
valado policy diff examples/go examples/go --base-config valado.yaml \
  --candidate-config valado-relaxed.yaml
```

Expected: `equivalent: false`, two added `allow-entry` changes, exit **0**.

Valado validates both sides, then compares semantic policy projections. Comments and YAML key
ordering do not create permission changes. The command does not call Git or compare source code.

## Review the architectural choice {#review-the-architectural-choice}

Ask whether the new dependency is intended, who owns that decision, and whether it should be a
lasting permission or a bounded exception. Keep that review separate from the implementation review.

A relaxed rule can be valid. The purpose of the comparison is to expose the choice, not to prohibit
policy evolution.

## Use the right signal in automation {#use-the-right-signal-in-automation}

A completed diff exits **0 even when policies differ**. Check `equivalent` and the reported changes
when your workflow needs policy-change approval. Do not use the diff exit status as an equivalence
gate.

If either side is `incomplete` or `invalid-policy`, the comparison exits **1**, omits
`equivalent` and returns `changes: []`. Invalid invocation exits **2**.

For separate Git revisions, provide two prepared checkouts as the explicit roots. Valado does not
create those checkouts. See the [CLI contract](/reference/cli/#policy-diff) for fields and
precedence.

## Check code and policy together {#check-code-and-policy-together}

Use [guard](/reference/cli/#guard) when the submitted change includes code and policy. It compares
the cumulative delta from a trusted approved baseline, rather than only the latest commit.

In the [mixed repository layout](/guides/project-boundaries/#separate-policies), adding a forbidden
dependency in `frontend/src/application/view.tsx` and later allowing that target in `valado.yaml`
produces these distinct outcomes:

| Operation                     | Outcome                                              |
| ----------------------------- | ---------------------------------------------------- |
| Candidate `check`             | Passes under the weakened policy.                    |
| `policy diff`                 | Completes with `equivalent: false`, exit **0**.      |
| Baseline-to-candidate `guard` | `mixed-change`, `technicalReady: false`, exit **1**. |

Splitting those edits into commits in one proposal does not change the result. A policy-only
proposal must change only the selected policy path. Even a technically ready policy-only result
requires independent review. Follow the [workflow guide](/guides/workflow/) for trusted inputs,
complete commands and repository-owned enforcement.

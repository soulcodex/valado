---
title: From finding to repair
description: Read a deterministic finding, explain its decision, repair the implementation and check the unchanged policy.
sidebar:
  label: Findings and repair
---

## Identify the decision {#identify-the-decision}

From the checkout root:

```sh
valado check examples/go --format json
```

The example returns one `dependency-not-allowed` finding. Read these fields together:

| Field           | Example                                        | Why it matters                         |
| --------------- | ---------------------------------------------- | -------------------------------------- |
| `source.unit`   | `internal/domain`                              | The unit making the dependency.        |
| `dependency.id` | `example.com/valado-example/internal/platform` | The direct dependency being judged.    |
| `rule`          | `domain-is-pure`                               | The selected architectural rule.       |
| `location`      | `internal/domain/order.go`, line `7`           | Where to inspect the code.             |
| `id`            | `f1_` followed by 64 hexadecimal characters    | The stable identity used by `explain`. |

JSON is the machine interface. Text output is for people and can change. Give an agent the actual
JSON, the declared policy and the relevant source, rather than asking it to infer the architectural
rule.

## Explain a current finding {#explain-a-current-finding}

Copy the full ID from the current result. The included example uses:

```sh
valado explain f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e examples/go
```

Expected: `decision: denied`, rule `domain-is-pure`, source `internal/domain`, target
`internal/platform`. Exit **1** is expected.

`explain` reruns the full analysis. It does not read a saved result or narrow analysis to that ID.
If a completed run no longer observes it, the result is `incomplete` with `finding-not-observed`.

## Repair the code {#repair-the-code}

For this small example, remove the platform import and its clock label from `Describe` in
`examples/go/internal/domain/order.go`:

```go
package domain

import "fmt"

type Order struct {
    ID string
}

func Describe(order Order) string {
    return fmt.Sprintf("order %s", order.ID)
}
```

This deliberately removes the example's timestamp label. If real behavior needs that information,
supply it through an allowed boundary instead of silently dropping the requirement.

Leave `valado.yaml` unchanged and run:

```sh
valado check examples/go
```

Expected: `pass`, exit **0**, no findings. Valado reports whether the dependency policy is
satisfied. Review and test the behavior of the repair separately.

## Handle every result {#handle-every-result}

The worked repair above uses Go. For source-file boundaries, follow the
[TypeScript frontend/backend](/guides/project-boundaries/) or [React/TSX](/guides/react-boundaries/)
examples. The same distinction between a violation and incomplete evidence applies.

| Result           | Action                                                                                          |
| ---------------- | ----------------------------------------------------------------------------------------------- |
| `pass`           | Review the change and any checks outside this policy.                                           |
| `violation`      | Inspect the finding and repair the implementation or explicitly review a policy change.         |
| `incomplete`     | Restore the missing source, toolchain or analysis evidence. Do not treat it as a pass.          |
| `invalid-policy` | Correct the policy, applicability or capability declaration before trusting dependency results. |

Next, [compare code repair with policy relaxation](/guides/policy-diff/).

---
title: From finding to repair
description: Read a deterministic finding, explain its decision, repair the implementation and check the unchanged policy.
sidebar:
  label: Findings and repair
---

## Identify the decision {#identify-the-decision}

From the checkout root, validate the example policy before evaluating dependencies:

```sh kind="commands"
valado config check examples/go
```

Configuration checking passes because the components and rules apply. It does not judge ordinary
dependency permissions.

<!-- rumdl-disable MD033 -->
<details>
<summary>Complete configuration output</summary>
<!-- rumdl-enable MD033 -->

```text kind="output"
config check: pass
config: valado.yaml
policy: 1319219e9668fbc03fce7bf4677281a0a345f7fb5bd52059e86937597614078f
summary: units=3 edges=4 violations=0 incomplete=0 invalid-policy=0 truncated=false
report:
  components:
  - domain kind=paths source-units=1 target-units=1 import-matches=0 selected-rule=domain-is-pure
  - infrastructure kind=paths source-units=1 target-units=0 import-matches=0 selected-rule=infrastructure-uses-declared-components
  - platform kind=paths source-units=1 target-units=1 import-matches=0 selected-rule=platform-is-pure
  overlaps: count=0
  contexts: mode=inferred inferred-count=0 inferred=[] declared-count=0 declared=[] observed-count=0 observed=[] dormant-count=0 dormant=[] undeclared-count=0 undeclared=[]
  coverage:
    unclassified-source-units: count=0 units=[]
    unclassified-target-units: count=0 units=[]
    ambiguous-source-units: count=0 units=[]
findings: none
```

</details>

```sh kind="commands"
valado check examples/go
```

```text kind="output"
check: violation
config: valado.yaml
policy: 1319219e9668fbc03fce7bf4677281a0a345f7fb5bd52059e86937597614078f
summary: units=3 edges=4 violations=1 incomplete=0 invalid-policy=0 truncated=false
findings:
- violation dependency-not-allowed: the dependency is not allowed
  id: f1_ae1a5758a1a1b257f18ad6a8dc43f34155dfa83721d8cc38a2a6c69d587ff823
  source: internal/domain (domain)
  dependency: example.com/valado-example/internal/platform (project)
  rule: domain-is-pure
  at internal/domain/order.go:7
```

The check exits **1**. Read these fields together:

| Field           | Example                                        | Why it matters                         |
| --------------- | ---------------------------------------------- | -------------------------------------- |
| `source.unit`   | `internal/domain`                              | The package making the dependency.     |
| `dependency.id` | `example.com/valado-example/internal/platform` | The direct dependency.                 |
| `rule`          | `domain-is-pure`                               | The selected architectural rule.       |
| `location`      | `internal/domain/order.go`, line `7`           | Where to inspect the code.             |
| `id`            | `f1_` followed by 64 hexadecimal characters    | The stable identity used by `explain`. |

For machine input, request JSON:

```sh kind="commands"
valado check examples/go --format json
```

<!-- rumdl-disable MD033 -->
<details>
<summary>Complete JSON result, formatted for reading</summary>
<!-- rumdl-enable MD033 -->

```json kind="output"
{
  "apiVersion": "valado.soulcodex.link/v1alpha1",
  "config": {
    "path": "valado.yaml"
  },
  "findings": [
    {
      "code": "dependency-not-allowed",
      "dependency": {
        "id": "example.com/valado-example/internal/platform",
        "kind": "project"
      },
      "id": "f1_ae1a5758a1a1b257f18ad6a8dc43f34155dfa83721d8cc38a2a6c69d587ff823",
      "location": {
        "line": 7,
        "path": "internal/domain/order.go"
      },
      "message": "the dependency is not allowed",
      "rule": "domain-is-pure",
      "source": {
        "component": "domain",
        "unit": "internal/domain"
      },
      "state": "violation"
    }
  ],
  "kind": "CheckResult",
  "policyHash": "1319219e9668fbc03fce7bf4677281a0a345f7fb5bd52059e86937597614078f",
  "result": "violation",
  "summary": {
    "edges": 4,
    "incomplete": 0,
    "invalidPolicy": 0,
    "truncated": false,
    "units": 3,
    "violations": 1
  }
}
```

</details>

JSON is the [machine contract](/reference/cli/#output-formats). The CLI emits canonical JSON on
one line with a trailing newline. Text output is for people and can change. Give an agent the
actual JSON, declared policy and relevant source so it can repair the denied dependency.

## Explain a current finding {#explain-a-current-finding}

Copy the full ID from the current result. The included example uses:

```sh kind="commands"
valado explain f1_ae1a5758a1a1b257f18ad6a8dc43f34155dfa83721d8cc38a2a6c69d587ff823 examples/go
```

<!-- rumdl-disable MD033 -->
<details>
<summary>Complete explanation output</summary>
<!-- rumdl-enable MD033 -->

```text kind="output"
explain: violation
config: valado.yaml
policy: 1319219e9668fbc03fce7bf4677281a0a345f7fb5bd52059e86937597614078f
summary: units=3 edges=4 violations=1 incomplete=0 invalid-policy=0 truncated=false
findings:
- violation dependency-not-allowed: the dependency is not allowed
  id: f1_ae1a5758a1a1b257f18ad6a8dc43f34155dfa83721d8cc38a2a6c69d587ff823
  source: internal/domain (domain)
  dependency: example.com/valado-example/internal/platform (project)
  rule: domain-is-pure
  at internal/domain/order.go:7
explanation:
  source: internal/domain components=[domain]
  rule: domain-is-pure component=domain kind=standard allowed-targets=[same(domain)] allowed-kinds=[standard-library]
  target: internal/platform kind=project components=[platform]
  decision: denied
```

</details>

The decision is `denied` and exit **1** is expected. `explain` reruns the full analysis. It does not
read a saved result or narrow analysis to that ID. If a completed run no longer observes it, the
result is `incomplete` with `finding-not-observed`.

## Repair the code {#repair-the-code}

Remove the platform import and its clock label from `Describe`:

```go kind="code" title="examples/go/internal/domain/order.go"
package domain

import "fmt"

type Order struct {
    ID string
}

func Describe(order Order) string {
    return fmt.Sprintf("order %s", order.ID)
}
```

This removes the example's timestamp label. If real behavior needs that information, supply it
through an allowed boundary instead of silently dropping the requirement.

Leave `valado.yaml` unchanged and run:

```sh kind="commands"
valado check examples/go
```

Expected: `pass`, exit **0**, no findings. Review and test the behavior of the repair separately.

## Compare a permission change {#compare-a-permission-change}

With the original source, `valado-relaxed.yaml` permits `domain` to use `platform`:

```sh kind="commands"
valado policy diff examples/go examples/go --base-config valado.yaml \
  --candidate-config valado-relaxed.yaml
```

<!-- rumdl-disable MD033 -->
<details>
<summary>Complete policy comparison output</summary>
<!-- rumdl-enable MD033 -->

```text kind="output"
policy diff: pass
equivalent: false
base: 1319219e9668fbc03fce7bf4677281a0a345f7fb5bd52059e86937597614078f
candidate: 568cfb10c7fe1d373df9ae96dfdaffc4678f2e331da1235b029f101c6e20600a
summary: changes=2 truncated=false
changes:
- added allow-entry domain-is-pure/component/platform
  after: allow-entry target=component(platform)
- added allow-entry domain-is-pure/kind/project
  after: allow-entry kind=project
findings: none
```

</details>

The unchanged source passes with `--config valado-relaxed.yaml`, with three units and four edges.
The comparison exits **0** while reporting `equivalent: false`. That is a policy decision requiring
review. It is not the code repair above. See [policy changes](/guides/policy-diff/).

## Handle every result {#handle-every-result}

For source-file boundaries, follow the complete
[TypeScript frontend/backend](/guides/project-boundaries/) or [React/TSX](/guides/react-boundaries/)
result and repair paths.

| Result           | Action                                                                             |
| ---------------- | ---------------------------------------------------------------------------------- |
| `pass`           | Review the change and any checks outside this policy.                              |
| `violation`      | Repair the implementation or explicitly review a policy change.                    |
| `incomplete`     | Restore missing source, toolchain or analysis evidence. Do not treat it as a pass. |
| `invalid-policy` | Correct policy, applicability or capability declarations before trusting results.  |

The [CLI reference](/reference/cli/#worked-example-examplesgo) owns exact commands, fields and
exits. Use [baseline-aware checking](/guides/workflow/) to assess code and policy changes together.

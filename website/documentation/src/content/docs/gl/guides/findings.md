---
title: Do achado á corrección
description: Interpreta un achado determinista, explica a súa decisión, corrixe a implementación e comproba a política sen cambiala.
sidebar:
  label: Achados e corrección
---

## Identifica a decisión {#identify-the-decision}

Desde a raíz da copia do repositorio, valida a política do exemplo antes de avaliar as dependencias:

```sh kind="commands"
valado config check examples/go
```

A comprobación da configuración pasa porque os compoñentes e as regras son aplicables. Non avalía
os permisos de dependencia ordinarios.

<!-- rumdl-disable MD033 -->
<details>
<summary>Saída completa da configuración</summary>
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

A comprobación remata co código **1**. Interpreta estes campos en conxunto:

| Campo           | Exemplo                                        | Por que importa                         |
| --------------- | ---------------------------------------------- | --------------------------------------- |
| `source.unit`   | `internal/domain`                              | O paquete que usa a dependencia.        |
| `dependency.id` | `example.com/valado-example/internal/platform` | A dependencia directa.                  |
| `rule`          | `domain-is-pure`                               | A regra arquitectónica seleccionada.    |
| `location`      | `internal/domain/order.go`, liña `7`           | Onde revisar o código.                  |
| `id`            | `f1_` seguido de 64 caracteres hexadecimais    | A identidade estable que usa `explain`. |

Para procesar o resultado mediante software, solicita JSON:

```sh kind="commands"
valado check examples/go --format json
```

<!-- rumdl-disable MD033 -->
<details>
<summary>Resultado JSON completo, formatado para facilitar a lectura</summary>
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

JSON é o [contrato para máquinas](/gl/reference/cli/#output-formats). A CLI emite JSON canónico
nunha soa liña cun salto de liña final. A saída de texto é para persoas e pode cambiar. Dálle ao
axente o JSON real, a política declarada e o código fonte pertinente para que poida corrixir a
dependencia denegada.

## Explica un achado actual {#explain-a-current-finding}

Copia o ID completo do resultado actual. O exemplo incluído usa:

```sh kind="commands"
valado explain f1_ae1a5758a1a1b257f18ad6a8dc43f34155dfa83721d8cc38a2a6c69d587ff823 examples/go
```

<!-- rumdl-disable MD033 -->
<details>
<summary>Saída completa da explicación</summary>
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

A decisión é `denied` e o código de saída esperado é **1**. `explain` volve executar a análise
completa. Non le un resultado gardado nin limita a análise a ese ID. Se unha execución completada
xa non o observa, o resultado é `incomplete` con `finding-not-observed`.

## Corrixe o código {#repair-the-code}

Elimina de `Describe` a importación de plataforma e a etiqueta de tempo que achega:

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

Isto elimina a etiqueta de marca de tempo do exemplo. Se o comportamento real necesita esa
información, achégaa a través dun límite permitido en vez de descartar o requisito sen indicalo.

Mantén `valado.yaml` sen cambios e executa:

```sh kind="commands"
valado check examples/go
```

Resultado esperado: `pass`, código de saída **0**, sen achados. Revisa e proba o comportamento da
corrección por separado.

## Compara un cambio de permisos {#compare-a-permission-change}

Co código fonte orixinal, `valado-relaxed.yaml` permite que `domain` use `platform`:

```sh kind="commands"
valado policy diff examples/go examples/go --base-config valado.yaml \
  --candidate-config valado-relaxed.yaml
```

<!-- rumdl-disable MD033 -->
<details>
<summary>Saída completa da comparación de políticas</summary>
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

O código fonte sen cambios pasa con `--config valado-relaxed.yaml`, con tres unidades e catro
arestas. A comparación remata co código **0** e indica `equivalent: false`. É unha decisión de
política que require revisión. Non é a corrección de código anterior. Consulta os
[cambios da política](/gl/guides/policy-diff/).

## Xestiona todos os resultados {#handle-every-result}

Para límites entre ficheiros de código fonte, segue os exemplos completos de resultados e
corrección en [frontend e backend en TypeScript](/gl/guides/project-boundaries/) ou
[React/TSX](/gl/guides/react-boundaries/).

| Resultado        | Acción                                                                                                                               |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `pass`           | Revisa o cambio e as comprobacións que quedan fóra desta política.                                                                   |
| `violation`      | Corrixe a implementación ou revisa de forma explícita un cambio da política.                                                         |
| `incomplete`     | Restaura o código fonte, a cadea de ferramentas ou a información de análise que falta. Non o trates como un resultado satisfactorio. |
| `invalid-policy` | Corrixe a política, a aplicabilidade ou as declaracións de capacidades antes de confiar nos resultados.                              |

A [referencia da CLI](/gl/reference/cli/#worked-example-examplesgo) define os comandos, campos e
códigos de saída exactos. Usa a [comprobación cunha base de referencia](/gl/guides/workflow/) para
avaliar os cambios de código e política en conxunto.

---
title: Del hallazgo a la corrección
description: Interpreta un hallazgo determinista, consulta su decisión, corrige el código y compruébalo con la misma política.
sidebar:
  label: Hallazgos y corrección
---

## Identifica la decisión {#identify-the-decision}

Desde la raíz del repositorio de Valado, valida la política del ejemplo antes de evaluar
dependencias:

```sh kind="commands"
valado config check examples/go
```

La configuración supera la validación porque los componentes y las reglas son aplicables. Esta
comprobación no evalúa los permisos de las dependencias ordinarias.

<!-- rumdl-disable MD033 -->
<details>
<summary>Salida completa de la validación de configuración</summary>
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

La comprobación devuelve el código de salida **1**. Lee estos campos juntos:

| Campo           | Ejemplo                                        | Para qué sirve                                 |
| --------------- | ---------------------------------------------- | ---------------------------------------------- |
| `source.unit`   | `internal/domain`                              | Paquete que utiliza la dependencia.            |
| `dependency.id` | `example.com/valado-example/internal/platform` | Dependencia directa.                           |
| `rule`          | `domain-is-pure`                               | Regla arquitectónica seleccionada.             |
| `location`      | `internal/domain/order.go`, línea `7`          | Ubicación que debes revisar.                   |
| `id`            | `f1_` seguido de 64 caracteres hexadecimales   | Identificador estable utilizado por `explain`. |

Para usar el resultado en herramientas, solicita JSON:

```sh kind="commands"
valado check examples/go --format json
```

<!-- rumdl-disable MD033 -->
<details>
<summary>Resultado JSON completo, formateado para facilitar la lectura</summary>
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

JSON es el [contrato para herramientas](/es/reference/cli/#output-formats). La CLI emite JSON
canónico en una línea con un salto de línea final. El texto es para personas y puede cambiar.
Entrega al agente el JSON real, la política declarada y el código relevante para que pueda corregir
la dependencia denegada.

## Explica un hallazgo actual {#explain-a-current-finding}

Copia el ID completo del resultado actual. El ejemplo incluido utiliza:

```sh kind="commands"
valado explain f1_ae1a5758a1a1b257f18ad6a8dc43f34155dfa83721d8cc38a2a6c69d587ff823 examples/go
```

<!-- rumdl-disable MD033 -->
<details>
<summary>Salida completa de la explicación</summary>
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

La decisión es `denied` y el código de salida esperado es **1**. `explain` repite el análisis
completo. No lee un resultado guardado ni limita el análisis a ese ID. Si una ejecución completada
ya no encuentra el hallazgo, el resultado es `incomplete` con `finding-not-observed`.

## Corrige el código {#repair-the-code}

Elimina de `Describe` la importación de `platform` y el texto de su reloj:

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

Esto elimina el texto de la marca de tiempo del ejemplo. Si el comportamiento real necesita esa
información, proporciónala por una vía permitida por la arquitectura. No descartes el requisito sin
revisarlo.

Mantén `valado.yaml` sin cambios y ejecuta:

```sh kind="commands"
valado check examples/go
```

Resultado esperado: `pass`, código de salida **0**, sin hallazgos. Revisa y prueba el comportamiento
de la corrección por separado.

## Compara un cambio de permisos {#compare-a-permission-change}

Con el código original, `valado-relaxed.yaml` permite que `domain` use `platform`:

```sh kind="commands"
valado policy diff examples/go examples/go --base-config valado.yaml \
  --candidate-config valado-relaxed.yaml
```

<!-- rumdl-disable MD033 -->
<details>
<summary>Salida completa de la comparación de políticas</summary>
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

El código sin cambios supera la comprobación con `--config valado-relaxed.yaml`, con tres unidades y
cuatro dependencias directas. La comparación devuelve el código **0** e indica `equivalent: false`.
Es una decisión de política que requiere revisión, distinta de la corrección anterior. Consulta los
[cambios de política](/es/guides/policy-diff/).

## Atiende todos los resultados {#handle-every-result}

Para límites entre archivos de código, sigue los ejemplos completos de resultados y corrección de
[frontend/backend TypeScript](/es/guides/project-boundaries/) o
[React/TSX](/es/guides/react-boundaries/).

| Resultado        | Acción                                                                                                       |
| ---------------- | ------------------------------------------------------------------------------------------------------------ |
| `pass`           | Revisa el cambio y las comprobaciones ajenas a esta política.                                                |
| `violation`      | Corrige el código o revisa explícitamente un cambio de política.                                             |
| `incomplete`     | Recupera el código, las herramientas o la evidencia de análisis que falten. No lo interpretes como `pass`.   |
| `invalid-policy` | Corrige la política, su aplicabilidad o las declaraciones de capacidades antes de confiar en los resultados. |

La [referencia de la CLI](/es/reference/cli/#worked-example-examplesgo) detalla los comandos, campos
y códigos de salida exactos. Usa la [comprobación respecto a una base](/es/guides/workflow/) para
evaluar juntos los cambios de código y política.

---
title: Hallazgos y corrección
description: Interpreta un hallazgo, consulta el motivo, corrige el código y vuelve a comprobarlo con la misma política.
sidebar:
  label: Hallazgos y corrección
---

## Identifica la decisión {#identify-the-decision}

Desde la raíz del repositorio de Valado:

```sh
valado check examples/go --format json
```

El ejemplo devuelve un hallazgo `dependency-not-allowed`. Lee estos campos juntos:

| Campo           | Ejemplo                                        | Para qué sirve                                 |
| --------------- | ---------------------------------------------- | ---------------------------------------------- |
| `source.unit`   | `internal/domain`                              | Unidad que utiliza la dependencia.             |
| `dependency.id` | `example.com/valado-example/internal/platform` | Dependencia directa evaluada.                  |
| `rule`          | `domain-is-pure`                               | Regla arquitectónica seleccionada.             |
| `location`      | `internal/domain/order.go`, línea `7`          | Ubicación que debes revisar.                   |
| `id`            | `f1_` y 64 caracteres hexadecimales            | Identificador estable utilizado por `explain`. |

JSON es la interfaz para herramientas. El texto es para personas y puede cambiar. Entrega al agente
el JSON real, la política declarada y el código relevante, en lugar de pedirle que deduzca la regla
arquitectónica.

## Consulta el motivo del hallazgo {#explain-a-current-finding}

Copia el ID completo del resultado actual. El ejemplo incluido utiliza:

```sh
valado explain f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e examples/go
```

Resultado esperado: `decision: denied`, regla `domain-is-pure`, origen `internal/domain` y destino
`internal/platform`. El código de salida esperado es **1**.

`explain` repite el análisis completo. No lee un resultado guardado ni limita el análisis al ID. Si
el análisis termina y ya no encuentra ese hallazgo, devuelve `incomplete` con
`finding-not-observed`.

## Corrige el código {#repair-the-code}

En este ejemplo, elimina de `Describe` la importación de plataforma y la referencia a
`platform.ClockLabel()`, en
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

Esta corrección elimina el texto que aportaba `ClockLabel`. Si tu aplicación necesita esa
información, haz que llegue por una vía permitida por la arquitectura. No descartes ese requisito
sin revisarlo.

Mantén `valado.yaml` sin cambios y ejecuta:

```sh
valado check examples/go
```

Resultado esperado: `pass`, código de salida **0**, sin hallazgos. Valado informa de si se cumple la
política de dependencias. Revisa y prueba el comportamiento de la corrección por separado.

## Atiende todos los resultados {#handle-every-result}

La corrección anterior utiliza Go. Para límites entre archivos, sigue los ejemplos de
[frontend/backend TypeScript](/es/guides/project-boundaries/) o
[React/TSX](/es/guides/react-boundaries/). La distinción entre un incumplimiento y la falta de
evidencia es la misma.

| Resultado        | Acción                                                                                        |
| ---------------- | --------------------------------------------------------------------------------------------- |
| `pass`           | Revisa el cambio y las comprobaciones ajenas a esta política.                                 |
| `violation`      | Inspecciona el hallazgo y corrige el código o revisa explícitamente un cambio de política.    |
| `incomplete`     | Recupera el código, las herramientas o la evidencia que falta. No lo interpretes como `pass`. |
| `invalid-policy` | Corrige la política, su aplicabilidad o la capacidad antes de confiar en los resultados.      |

Después, [compara corregir el código con flexibilizar la política](/es/guides/policy-diff/).

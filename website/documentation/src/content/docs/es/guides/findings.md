---
title: Hallazgos y corrección
description: Lee un hallazgo, explica su decisión, corrige la implementación y comprueba la política sin modificarla.
sidebar:
  label: Hallazgos y corrección
---

## Identifica la decisión {#identify-the-decision}

Desde la raíz del repositorio de Valado:

```sh
./bin/valado check examples/go --format json
```

El ejemplo devuelve un hallazgo `dependency-not-allowed`. Lee estos campos juntos:

| Campo           | Ejemplo                                        | Para qué sirve                             |
| --------------- | ---------------------------------------------- | ------------------------------------------ |
| `source.unit`   | `internal/domain`                              | Unidad que utiliza la dependencia.         |
| `dependency.id` | `example.com/valado-example/internal/platform` | Dependencia directa evaluada.              |
| `rule`          | `domain-is-pure`                               | Regla arquitectónica seleccionada.         |
| `location`      | `internal/domain/order.go`, línea `7`          | Ubicación que debes revisar.               |
| `id`            | `f1_` y 64 caracteres hexadecimales            | Identidad estable utilizada por `explain`. |

JSON es la interfaz para herramientas. El texto es para personas y puede cambiar. Entrega al agente
el JSON real, la política declarada y el código relevante, en lugar de pedirle que deduzca la regla
arquitectónica.

## Explica un hallazgo actual {#explain-a-current-finding}

Copia el ID completo del resultado actual. El ejemplo incluido utiliza:

```sh
./bin/valado explain f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e examples/go
```

Resultado esperado: `decision: denied`, regla `domain-is-pure`, origen `internal/domain` y destino
`internal/platform`. La salida **1** es la esperada.

`explain` repite el análisis completo. No lee un resultado guardado ni limita el análisis al ID. Si
un análisis completado ya no lo observa, devuelve `incomplete` con `finding-not-observed`.

## Corrige el código {#repair-the-code}

En este ejemplo, elimina la importación de plataforma y su etiqueta de reloj de `Describe`, en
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

Esto elimina expresamente la etiqueta temporal del ejemplo. Si el comportamiento real necesita esa
información, entrégala mediante un límite permitido en lugar de descartar el requisito sin
revisarlo.

Mantén `valado.yaml` sin cambios y ejecuta:

```sh
./bin/valado check examples/go
```

Resultado esperado: `pass`, salida **0**, sin hallazgos. Valado informa de si se cumple la política
de dependencias. Revisa y prueba el comportamiento de la corrección por separado.

## Atiende todos los resultados {#handle-every-result}

| Resultado        | Acción                                                                                       |
| ---------------- | -------------------------------------------------------------------------------------------- |
| `pass`           | Revisa el cambio y las comprobaciones ajenas a esta política.                                |
| `violation`      | Inspecciona el hallazgo y corrige el código o revisa explícitamente un cambio de política.   |
| `incomplete`     | Recupera el código, la herramienta o la evidencia que falta. No lo interpretes como un pase. |
| `invalid-policy` | Corrige la política, su aplicabilidad o la capacidad antes de confiar en los resultados.     |

Después, [compara la corrección con flexibilizar la política](/es/guides/policy-diff/).

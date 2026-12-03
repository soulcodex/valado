---
title: Do achado á corrección
description: Interpreta un achado determinista, explica a súa decisión, corrixe a implementación e comproba a política sen cambiala.
sidebar:
  label: Achados e corrección
---

## Identifica a decisión {#identify-the-decision}

Desde a raíz da copia do repositorio:

```sh
valado check examples/go --format json
```

O exemplo devolve un achado `dependency-not-allowed`. Interpreta estes campos en conxunto:

| Campo           | Exemplo                                        | Por que importa                         |
| --------------- | ---------------------------------------------- | --------------------------------------- |
| `source.unit`   | `internal/domain`                              | A unidade que usa a dependencia.        |
| `dependency.id` | `example.com/valado-example/internal/platform` | A dependencia directa que se avalía.    |
| `rule`          | `domain-is-pure`                               | A regra arquitectónica seleccionada.    |
| `location`      | `internal/domain/order.go`, liña `7`           | Onde revisar o código.                  |
| `id`            | `f1_` seguido de 64 caracteres hexadecimais    | A identidade estable que usa `explain`. |

JSON é a interface para máquinas. A saída de texto é para persoas e pode cambiar. Dálle ao axente
o JSON real, a política declarada e o código fonte pertinente, en vez de pedirlle que deduza a
regra arquitectónica.

## Explica un achado actual {#explain-a-current-finding}

Copia o ID completo do resultado actual. O exemplo incluído usa:

```sh
valado explain f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e examples/go
```

Resultado esperado: `decision: denied`, regra `domain-is-pure`, orixe `internal/domain`, destino
`internal/platform`. O código de saída esperado é **1**.

`explain` volve executar a análise completa. Non le un resultado gardado nin limita a análise a ese
ID. Se unha execución completada xa non o observa, o resultado é `incomplete` con
`finding-not-observed`.

## Corrixe o código {#repair-the-code}

Neste pequeno exemplo, elimina a importación de plataforma e a etiqueta de marca de tempo que
achega a `Describe` en `examples/go/internal/domain/order.go`:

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

Isto elimina deliberadamente a etiqueta de marca de tempo do exemplo. Se o comportamento real
necesita esa información, achégaa a través dun límite permitido en vez de descartar o requisito
sen indicalo.

Mantén `valado.yaml` sen cambios e executa:

```sh
valado check examples/go
```

Resultado esperado: `pass`, código de saída **0**, sen achados. Valado informa de se se cumpre a
política de dependencias. Revisa e proba o comportamento da corrección por separado.

## Xestiona todos os resultados {#handle-every-result}

A corrección do exemplo anterior usa Go. Para límites entre ficheiros de código fonte, sigue os
exemplos de [frontend e backend en TypeScript](/gl/guides/project-boundaries/) ou
[React/TSX](/gl/guides/react-boundaries/). A mesma distinción entre un incumprimento e evidencia
incompleta segue sendo aplicable.

| Resultado        | Acción                                                                                                                |
| ---------------- | --------------------------------------------------------------------------------------------------------------------- |
| `pass`           | Revisa o cambio e as comprobacións que quedan fóra desta política.                                                    |
| `violation`      | Revisa o achado e corrixe a implementación ou revisa de forma explícita un cambio da política.                        |
| `incomplete`     | Restaura o código fonte, a cadea de ferramentas ou a evidencia de análise que falta. Non é un `pass`.                 |
| `invalid-policy` | Corrixe a política, a aplicabilidade ou a declaración de capacidades antes de confiar nos resultados de dependencias. |

Despois, [compara a corrección do código coa flexibilización da política](/gl/guides/policy-diff/).

---
title: Empieza con Valado
description: Crea una política arquitectónica y comprueba tu repositorio con el comando Valado instalado.
sidebar:
  label: Empieza
---

## Empieza con Valado instalado {#check-installation}

[Instala con cURL o Homebrew](/es/guides/installation/) y comprueba que tu terminal puede ejecutar:

```sh
valado --version
```

Ejecuta los siguientes comandos desde la raíz de tu repositorio. El
[contrato del adaptador](/es/adapters/go/) define los requisitos del análisis, como la herramienta
local y la evidencia de dependencias.

Para trabajar en la política con un agente, [añade la skill opcional](/es/guides/agent-skill/).

## Crea una política {#create-a-policy}

```sh
valado init .
```

`init` crea un `valado.yaml` inicial sin sobrescribir una ruta existente. Ábrelo y declara tus
componentes y permisos de dependencia. La política vacía no clasifica una base de código existente.
Consulta [tu primera política](/es/guides/first-policy/) para entender los selectores y las reglas.

## Valida y comprueba {#validate-and-check}

```sh
valado config check .
valado check .
```

`config check` valida la declaración según el contexto de código seleccionado. `check` evalúa las
dependencias directas según esa política. Corrige los límites cruzados y repite la comprobación.

Un pase termina con **0**. Un incumplimiento, análisis incompleto o política inválida termina con
**1**. Una invocación inválida termina con **2**.
[Lee los hallazgos](/es/guides/findings/#handle-every-result) antes de decidir si un cambio puede
continuar.

Usa una raíz explícita para un proyecto dentro de otro repositorio Git. Sin ella, el descubrimiento
puede seleccionar la raíz del worktree exterior.

## Sigue un ejemplo concreto {#follow-a-concrete-example}

Las guías usan `examples/go` del
[repositorio de Valado](https://github.com/soulcodex/valado/tree/main/examples/go). Usa ese ejemplo
con el comando instalado. Importa `internal/platform` desde `internal/domain` de forma intencional,
por lo que `valado check examples/go` informa de un incumplimiento.

Continúa con [tu primera política](/es/guides/first-policy/) o consulta la
[referencia de la CLI](/es/reference/cli/) para la resolución de rutas y los estados de salida.

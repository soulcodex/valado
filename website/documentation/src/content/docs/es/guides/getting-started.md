---
title: Empieza con Valado
description: Compila Valado desde el código fuente y ejecuta el ejemplo con un incumplimiento arquitectónico intencional.
sidebar:
  label: Empieza
---

## Compila desde el código fuente {#build-from-a-checkout}

Necesitas acceso a una copia del repositorio de Valado y **Go 1.27.4**. Desde su raíz:

```sh
go build -o bin/valado ./cmd/valado
```

El binario queda en `bin/valado`. Esta guía lo usa directamente, sin cambiar `PATH`. La compilación
puede descargar dependencias de la CLI. El análisis posterior desactiva la resolución de Go mediante
red y necesita las dependencias disponibles localmente.

## Valida la política del ejemplo {#validate-the-example-policy}

Desde la misma raíz:

```sh
./bin/valado config check examples/go
```

Resultado esperado: `config check: pass`, salida **0**. Los componentes y la política son aplicables
al contexto de compilación seleccionado. Eso no significa que las dependencias estén permitidas.

## Detecta el límite cruzado {#detect-the-crossed-boundary}

```sh
./bin/valado check examples/go
```

Resultado esperado: `check: violation`, salida **1**. El ejemplo importa `internal/platform` desde
`internal/domain` de forma intencional. La regla `domain-is-pure` lo prohíbe. El hallazgo señala
`internal/domain/order.go:7`.

La salida 1 es el resultado esperado de la política, no un fallo de instalación.

## Empieza en tu repositorio {#start-in-your-repository}

Con el binario compilado disponible en `PATH`, ejecuta desde tu repositorio:

```sh
valado init .
valado config check .
valado check .
```

`init` crea un `valado.yaml` inicial sin sobrescribir una ruta existente. Declara componentes y
reglas antes de comprobar un repositorio con código. La política vacía no clasifica una base de
código existente.

Usa una raíz explícita para un ejemplo dentro de otro repositorio Git. Sin ella, el descubrimiento
puede seleccionar la raíz del worktree.

Continúa con [tu primera política](/es/guides/first-policy/). Consulta el
[adaptador de Go](/es/adapters/go/) para el contexto de compilación y la
[referencia de la CLI](/es/reference/cli/) para la resolución de rutas y los estados de salida.

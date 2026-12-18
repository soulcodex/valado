---
title: Adaptador de Go
description: Alcance del análisis de Go, requisitos locales, evidencia disponible y límites explícitos.
sidebar:
  label: Soporte de Go
---

## Alcance del análisis {#analysis-scope}

Valado incluye soporte para Go. Crea la política con `valado init .`.
Las comprobaciones usan Go por defecto. También puedes seleccionarlo con `--adapter go`.

El adaptador de Go aporta evidencia sobre paquetes e importaciones al núcleo de políticas
independiente del lenguaje.

Analiza **importaciones directas** de los paquetes seleccionados por `go.mod` o `go.work` en la
raíz, incluidas las variantes de pruebas. Cada paquete es una unidad lógica. Un paquete en la raíz
seleccionada es `.`.

## Prepara evidencia local {#prepare-local-evidence}

Necesitas Go instalado en tu equipo. Las sustituciones locales y los workspaces solo se aceptan
dentro de la raíz seleccionada. Las dependencias necesarias deben estar disponibles localmente.

Valado no descarga módulos ni herramientas de Go durante el análisis. El análisis ignora la
configuración y las opciones de Go del usuario, incluidas `GOFLAGS`, y usa su propio entorno
controlado sin conexión.

## Comprobaciones de capacidades {#supported-capability-checks}

Una capacidad puede conceder el uso directo de funciones exportadas a nivel de paquete de un
paquete Go seleccionado.
`config check` valida la identidad del paquete, su pertenencia al componente y la existencia de los
miembros.

Las capacidades no admiten tipos, métodos, variables ni constantes. Cada uso registrado debe cumplir
la declaración. Una excepción ordinaria no permite saltarse las restricciones de una capacidad.

## Límites explícitos {#explicit-limits}

- No analiza dependencias transitivas.
- Las importaciones cgo producen evidencia incompleta.
- Un repositorio no vacío sin `go.mod` o `go.work` en la raíz devuelve `root-module-missing` como
  `incomplete` al seleccionar Go sin esa evidencia de módulo o workspace.
- Un resultado `pass` solo cubre el contexto local seleccionado, no todas las configuraciones
  posibles.
- La excepción de repositorio vacío solo admite directorios vacíos, la política seleccionada y
  metadatos Git en la raíz. Otras entradas y enlaces simbólicos impiden aceptarlo.

La validación comprueba la declaración. El análisis comprueba la evidencia de dependencias. Un
resultado `pass` en la validación no demuestra que el código cumpla la política. Interpreta cada
resultado según el alcance del adaptador y el contexto de compilación seleccionado.

Consulta las [capacidades](/es/reference/policy/#capabilities) y la
[gestión de resultados](/es/guides/findings/#handle-every-result).

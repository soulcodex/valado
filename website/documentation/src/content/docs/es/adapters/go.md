---
title: Adaptador de Go
description: Comprueba las importaciones directas de Go según tu política arquitectónica, prepara las dependencias y conoce los límites del análisis.
sidebar:
  label: Soporte de Go
---

## Alcance del análisis {#analysis-scope}

Valado incluye soporte para Go. Inicializa una política genérica con `valado init .`.
Los comandos de análisis usan Go por defecto. Usa `--adapter go` para seleccionarlo explícitamente.

El adaptador de Go aporta evidencia sobre paquetes e importaciones al motor de políticas
independiente del lenguaje.

El adaptador analiza **importaciones directas** de los paquetes seleccionados por `go.mod` o
`go.work` en la raíz del repositorio, incluidas las variantes de pruebas. Un paquete Go es una
unidad lógica de código. Un paquete en la raíz seleccionada es `.`. Las rutas de componentes
seleccionan paquetes, mientras que las ubicaciones de hallazgos señalan archivos de código. Por
ejemplo, `internal/domain` es el paquete e `internal/domain/order.go:7` una ubicación de
importación. La [política completa de Go](/es/guides/first-policy/) deniega de forma deliberada su
dependencia del proyecto hacia `internal/platform`.

## Prepara evidencia local {#prepare-local-evidence}

Necesitas las herramientas de Go disponibles localmente. Las sustituciones locales y los workspaces
solo se aceptan dentro de la raíz seleccionada. Las dependencias necesarias para el análisis deben
estar disponibles localmente. En la
[estructura mixta](/es/guides/project-boundaries/#separate-policies), un `go.work` raíz selecciona
`backend`. Si eliges `backend` como raíz de análisis, se usa su propio `go.mod`. La ubicación de la
política no cambia la búsqueda de módulos ni el punto de referencia de las rutas de componentes.

Valado no descarga módulos ni herramientas de Go durante el análisis. Ignora la configuración y las
opciones de Go del usuario, incluidas `GOFLAGS`, y usa su propio entorno controlado sin conexión.

Para [guard](/es/reference/cli/#guard), indica los valores nativos reales esperados de
`--go-version`, `--goos`, `--goarch` y `--cgo` (`0` o `1`). Las cuatro opciones son obligatorias. El
contexto observado debe coincidir. Estas opciones no seleccionan otro destino de compilación.

## Comprobaciones de capacidades admitidas {#supported-capability-checks}

Una capacidad puede conceder el uso directo de funciones exportadas a nivel de paquete,
identificadas por nombre, de un paquete Go seleccionado. `config check` valida la identidad del
paquete, su pertenencia al componente y la existencia de los miembros.

Las capacidades no admiten tipos, métodos, variables ni constantes. Cada uso registrado debe cumplir
la declaración de capacidad. Una excepción ordinaria no anula una decisión regulada por una
capacidad.

## Límites explícitos {#explicit-limits}

- No se analizan dependencias transitivas.
- Las importaciones cgo producen evidencia incompleta.
- Un repositorio no vacío sin `go.mod` o `go.work` en la raíz devuelve `root-module-missing` como
  `incomplete` al seleccionar Go sin esa evidencia de módulo o workspace.
- Un resultado `pass` cubre el contexto local de compilación seleccionado, no todas las
  configuraciones posibles.
- La excepción de repositorio vacío solo admite directorios vacíos, la política seleccionada y
  metadatos Git en la raíz. Otras entradas y enlaces simbólicos impiden aceptarlo.

La validación de la política comprueba la declaración. El análisis del código comprueba la evidencia
de dependencias. Un `pass` en la validación no demuestra que el código cumpla la política.
Interpreta el resultado según el alcance del adaptador y el contexto de compilación seleccionado.

Las comprobaciones evalúan dependencias directas `project`, `external` y `standard-library` con el
mismo modelo de políticas que TypeScript. Cada dependencia necesita su permiso aplicable. Un
repositorio mixto requiere
[comprobaciones explícitas para cada adaptador](/es/guides/project-boundaries/#separate-policies).

Consulta la [semántica de capacidades](/es/reference/policy/#capabilities) y la
[gestión de resultados](/es/guides/findings/#handle-every-result).

---
title: CLI y resultados
description: Comandos exactos, resolución de raíces, formatos de resultado y códigos de salida.
---

Valado comprueba políticas arquitectónicas mediante un núcleo independiente del lenguaje y
adaptadores de análisis. Go viene integrado. TypeScript utiliza un adaptador externo opcional.
Informa del resultado y devuelve un código de salida. El motor evalúa los permisos declarados.
La configuración del repositorio determina si el resultado bloquea la integración. Valado no
modifica el código ni configura las protecciones del repositorio.

## Instalación {#install}

[Instala Valado con cURL o Homebrew](/es/guides/installation/). Los ejemplos utilizan el comando
`valado` disponible en `PATH`. El adaptador de análisis necesita sus herramientas locales y la
evidencia de dependencias.

## Invocación {#invocation}

```text
valado init [root] --adapter go|typescript [--config <file>]
valado config check [root] [--config <file>] [--format text|json]
valado check [root] [--config <file>] [--format text|json]
valado explain <finding-id> [root] [--config <file>] [--format text|json]
valado policy diff <base-root> <candidate-root> [--base-config <file>] \
  [--candidate-config <file>] [--format text|json]
```

`--format` solo acepta `text` o `json`. El valor predeterminado es `text`. `--config` utiliza
`valado.yaml` en la raíz seleccionada.

## Selección de adaptador y proyectos {#adapter-and-project-selection}

Init exige un adaptador explícito y lo guarda en `analysis.adapter`. Los comandos de análisis leen
esa selección. `--adapter go` o `--adapter typescript` permiten cambiarla para una ejecución.
Si se omite `analysis`, se usa Go. Valado no deduce el lenguaje.

TypeScript utiliza por defecto `tsconfig.json` en la raíz y sus referencias admitidas. La opción
repetible `--project <file>` sustituye esa selección por contextos explícitos. Las rutas parten de
la raíz seleccionada. Go no acepta este selector de proyectos de TypeScript. El manifiesto no
incluye un array `projects`. Consulta el
[contrato de TypeScript](/es/adapters/typescript/#choose-compiler-contexts).

Seleccionar un adaptador determina la evidencia de código, no los permisos de dependencia. El
motor de políticas no deduce el comportamiento del compilador. Usa contextos equivalentes al
comprobar o comparar políticas. Si falta un adaptador o es incompatible, Valado no descarga otro
ni cambia de lenguaje.

## Raíz y configuración {#root-and-config-resolution}

- Una raíz explícita se resuelve de forma canónica. Un `--config` relativo parte de esa raíz. Uno
  absoluto solo se acepta si se resuelve dentro de ella.
- Sin raíz explícita, la búsqueda de la raíz empieza en el directorio actual. Si se indica
  `--config`, empieza en el directorio que contiene ese archivo. Si encuentra un marcador `.git` en
  ese directorio o en alguno de sus directorios superiores, usa la raíz del worktree. En otro caso,
  usa el directorio inicial.
- Se comprueba que las rutas estén dentro de la raíz después de resolver enlaces simbólicos. En
  comandos de lectura, una política ausente es `invalid-policy` y una ruta fuera de la raíz es
  `incomplete`.
- `init` puede crear una política ausente si el directorio que la contiene ya existe y queda dentro
  de la raíz. Una ruta exterior o un directorio contenedor inexistente son errores de invocación.
- Un número incorrecto de argumentos, un formato no admitido o una raíz vacía donde es obligatoria
  invalidan la invocación.

Usa raíces explícitas para ejemplos anidados en otro repositorio Git.

## Códigos de salida {#exit-status}

| Código | Significado                                                                                                                                                                                  |
| ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `0`    | Resultado `pass`, comparación completada aunque no sea equivalente o archivo inicial creado.                                                                                                 |
| `1`    | Resultado distinto de `pass`: `violation`, `incomplete` o `invalid-policy`. Incluye un hallazgo que `explain` ya no encuentra y una política cuyo resultado no es `pass` en una comparación. |
| `2`    | Invocación o formato inválidos, ID mal formado, fallo de destino de `init` o fallo de ejecución/salida de la CLI.                                                                            |

Con el código de salida 2, la CLI escribe un mensaje breve y seguro en stderr, como
`valado: invalid invocation`. No emite un resultado estructurado.

## Formatos de salida {#output-formats}

El texto es para personas y puede cambiar. JSON es el contrato para herramientas: JSON canónico RFC
8785 con un salto de línea final. El orden de campos es canónico, no el orden original.

Cada resultado JSON contiene `apiVersion`, `kind`, `result`, `summary` y `findings`. Los campos de
tipo lista siempre aparecen como arrays, aunque estén vacíos (`[]`). `policyHash`, `config`,
`report`, `equivalent`, `explanation` y fragmentos de cambios se omiten cuando no están disponibles.

Los resultados de análisis (`config check`, `check` y `explain`) usan estos campos de resumen.
`PolicyDiffResult` utiliza `summary.changes` y `summary.truncated` en su lugar.

| Campo           | Significado                                                                 |
| --------------- | --------------------------------------------------------------------------- |
| `units`         | Unidades distintas de código del proyecto analizadas.                       |
| `edges`         | Relaciones distintas de dependencia directa.                                |
| `violations`    | Incumplimientos contados antes de limitar la lista.                         |
| `incomplete`    | Hallazgos de evidencia incompleta contados antes de limitar la lista.       |
| `invalidPolicy` | Hallazgos de política inválida contados antes de limitar la lista.          |
| `truncated`     | Indica que se han omitido entradas de alguna lista para respetar el límite. |

Las rutas de salida son relativas al repositorio. La raíz puede aparecer como unidad o destino
lógico `.`. Una ubicación de archivo nunca usa `.`. La salida no expone rutas absolutas, valores del
entorno, texto bruto del parser ni trazas de dependencias aceptadas.

## `init` {#init}

Crea un archivo de política solo si esa ruta aún no existe. El directorio que lo contiene debe
existir y estar dentro de la raíz. Nunca sobrescribe una ruta existente, tampoco un enlace
simbólico. No crea CI, reglas de responsables, configuración del proveedor ni ramas.

`init` comprueba que el adaptador esté disponible y pueda ejecutarse antes de escribir. Si falta
o es incompatible, no modifica el destino. Instala el adaptador por separado.

La [política inicial](/es/reference/policy/#manifest-location-and-schema-pin) guarda
`analysis.adapter`. Edita sus componentes y reglas antes de comprobar un proyecto existente. La
inicialización puede preparar un directorio vacío, pero no analiza el proyecto.

## `config check` {#config-check}

Valida la política, su compatibilidad con el adaptador y si puede aplicarse al código seleccionado.
No comprueba si las dependencias ordinarias cumplen los permisos. Su resultado es `pass`,
`incomplete` o `invalid-policy`, nunca `violation`.

Un análisis completado sin diagnósticos incluye `report` con evidencia de aplicabilidad. También
lo incluye cuando los hallazgos de aplicabilidad o de capacidades producen `invalid-policy`.

| Campo de `report` | Contenido                                                                                                                                                                    |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `components`      | Componentes ordenados por nombre, con su tipo, recuentos de unidades de origen y destino, coincidencias de importaciones exactas y regla de mayor prioridad cuando es única. |
| `overlaps`        | Unidades que coinciden con varios componentes de rutas y sus nombres.                                                                                                        |
| `contexts`        | Modo `inferred` o `declared`, recuentos exactos y listas acotadas.                                                                                                           |
| `coverage`        | Orígenes y destinos propios sin clasificar, y empates de prioridad máxima entre componentes.                                                                                 |

Un resultado `pass` confirma que la política es válida y compatible con el adaptador. No demuestra
que las dependencias cumplan los permisos.

## `check` {#check}

Evalúa dependencias directas verificadas según la política compilada. Puede devolver `pass`,
`violation`, `incomplete` o `invalid-policy`. La precedencia es `invalid-policy`, después
`incomplete` y después `violation`.

Los hallazgos reciben un ID tras la compilación semántica: `f1_` y 64 caracteres hexadecimales en
minúscula. Se deduplican y ordenan por ID. Los fallos previos de destino, manifiesto o descripción
del adaptador no tienen ID.

| Campo del hallazgo | Contenido                                                         |
| ------------------ | ----------------------------------------------------------------- |
| `state`            | Estado del hallazgo.                                              |
| `code`             | Código estable en formato `lower-kebab`.                          |
| `message`          | Mensaje fijo y seguro.                                            |
| `location`         | Ruta relativa, número de línea mayor que cero y columna opcional. |
| `source`           | `unit`, `component` o ambos.                                      |
| `dependency`       | `id` y `kind`: `project`, `external` o `standard-library`.        |
| `rule`             | ID de la regla seleccionada.                                      |
| `capability`       | Capacidad que regula la dependencia, cuando corresponda.          |
| `context`          | Valor de contexto observado, cuando corresponda.                  |

Un resultado `pass` tiene `findings: []` y no emite una traza de dependencias aceptadas.

## `explain` {#explain}

Valida el ID antes de resolver el destino y repite el análisis completo de `check`. El ID no
restringe archivos, paquetes, dependencias ni alcance. No reutiliza resultados guardados.

- Un ID mal formado, argumentos incorrectos o un formato no admitido producen el código de salida 2.
- Si el análisis completo observa el hallazgo, devuelve `violation`, un hallazgo y `explanation`.
- Si no lo observa, devuelve `incomplete`, `finding-not-observed` y el código de salida 1.
- Un análisis bloqueado conserva `invalid-policy` o `incomplete` con su evidencia. Nunca presenta
  un hallazgo antiguo como un resultado `pass`.

| Campo de `explanation` | Información incluida                                                                                       |
| ---------------------- | ---------------------------------------------------------------------------------------------------------- |
| `source`               | Unidad, componentes coincidentes y, si procede, contexto, modo y pertenencia a la declaración.             |
| `rule`                 | ID, componente origen, prioridad, tipo, destinos permitidos y tipos de dependencia.                        |
| `target`               | Unidad destino propia si existe, tipo de dependencia y componentes coincidentes.                           |
| `decision`             | `allowed`, `denied` o `unclassified-target`, con evidencia de capacidad o excepción activa si corresponde. |

No se emite el texto de motivo, responsable o referencia de capacidades y excepciones.

## `policy diff` {#policy-diff}

Requiere dos raíces explícitas no vacías. `--base-config` parte de la raíz base y
`--candidate-config` de la candidata. Ambos usan `valado.yaml` por defecto y deben permanecer dentro
de su raíz.

No ejecuta Git ni compara el código fuente o los bytes de los archivos YAML. Valida ambas políticas
como `config check` y después compara su significado. Comentarios y orden de claves no alteran la
equivalencia.

Una comparación completada devuelve `result: "pass"`, ambos hashes y `equivalent`. Devuelve el
código de salida **0 incluso si `equivalent` es `false`**. Si una política no devuelve `pass`,
produce `invalid-policy` o `incomplete`, hallazgos que indican a qué política corresponden y el
código de salida 1. Omite `equivalent` y devuelve `changes: []`. Prevalece `invalid-policy` sobre
`incomplete`.

Las entidades de cambio son `limits`, `contexts`, `component`, `rule`, `allow-entry`, `capability` y
`exception`. Cada cambio tiene `action` (`added`, `removed` o `changed`), `entity`, `identity` y
solo los fragmentos `before`/`after` aplicables. El motivo, responsable y referencia de
capacidades/excepciones solo aparecen como huellas SHA-256.

## Ejemplo verificado {#worked-example-examplesgo}

Desde la raíz del repositorio de Valado:

```sh
valado config check examples/go
valado check examples/go
valado check examples/go --config valado-relaxed.yaml
valado policy diff examples/go examples/go \
  --base-config valado.yaml --candidate-config valado-relaxed.yaml
```

La validación devuelve `pass`. El segundo comando detecta un incumplimiento y devuelve el código
de salida 1. Al flexibilizar la política, el mismo código devuelve `pass`. La comparación devuelve
`equivalent: false`, dos permisos añadidos y el código de salida 0.

El ejemplo original tiene tres unidades, cuatro dependencias y un incumplimiento en
`internal/domain/order.go:7`. El ID del hallazgo es
`f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e`.

Consulta la [corrección paso a paso](/es/guides/findings/) y la
[revisión de permisos](/es/guides/policy-diff/). La salida literal de la CLI conserva sus
identificadores en inglés.

---
title: CLI y resultados
description: Comandos exactos, resolución de raíces, formatos de resultado y códigos de salida.
---

Valado es una CLI de políticas arquitectónicas con un núcleo independiente del lenguaje y
adaptadores de análisis. Go viene integrado. TypeScript utiliza un adaptador externo opcional.
Informa de los resultados y devuelve un código de salida que pueden usar los scripts. El motor
evalúa los permisos declarados. La configuración del repositorio determina si el resultado bloquea
la integración. Valado no modifica el código ni configura las protecciones del repositorio.

## Instalación {#install}

[Instala Valado con cURL o Homebrew](/es/guides/installation/). Los ejemplos suponen que `valado`
está en tu `PATH`. El adaptador de análisis necesita sus herramientas locales y evidencia de
dependencias.

## Invocación {#invocation}

```text kind="code" title="Sintaxis de los comandos"
valado init [root] [--config <file>] [--hooks]
valado config check [root] [--config <file>] [--format text|json]
valado check [root] [--config <file>] [--format text|json]
valado explain <finding-id> [root] [--config <file>] [--format text|json]
valado policy diff <base-root> <candidate-root> [--base-config <file>] \
  [--candidate-config <file>] [--format text|json]
valado guard [root] --base <commit> (--candidate <commit> | --staged)
valado hooks setup [root] --base <commit> [--yes]
valado hooks check --receipt-sha256 <digest> [--format text|json]
valado hooks remove [root] [--yes]
```

`--format` usa `text` por defecto. Solo acepta `text` y `json`.
`--config` usa `valado.yaml` en la raíz seleccionada por defecto.

## Selección de adaptador y proyectos {#adapter-and-project-selection}

`config check`, `check`, `explain`, `policy diff`, `guard` y `hooks setup` aceptan `--adapter go` o
`--adapter typescript` para esa ejecución. Go es el valor predeterminado. Repite la misma selección
en cada comando. Valado no deduce el lenguaje ni guarda el adaptador en la política. `init` no
acepta `--adapter` ni `--project`.

TypeScript usa por defecto el `tsconfig.json` raíz y sus referencias admitidas. La opción repetible
`--project <file>` sustituye esa selección por contextos de proyecto explícitos. Las rutas parten de
la raíz seleccionada. Go no acepta el selector de proyectos de TypeScript. El manifiesto no admite
un array `projects`. Consulta el
[contrato de TypeScript](/es/adapters/typescript/#choose-compiler-contexts).

Seleccionar un adaptador determina la evidencia de código. No concede permisos de dependencia ni
hace que el motor de políticas deduzca el comportamiento del compilador. Usa los mismos contextos de
adaptador y proyecto al comprobar y comparar políticas. Si falta un adaptador o es incompatible,
Valado no descarga otro ni cambia de lenguaje.

## Raíz y configuración {#root-and-config-resolution}

Estas reglas describen `init`, `config check`, `check` y `explain`. `policy diff` usa dos raíces
explícitas. Guard y los hooks gestionados exigen además la raíz del worktree de Git.

- Con un `[root]` explícito, Valado resuelve ese directorio de forma canónica. Un `--config`
  relativo parte de la raíz. Uno absoluto solo se acepta si se resuelve dentro de ella.
- Sin `[root]`, Valado parte del directorio de trabajo del proceso. Si se indica `--config`, parte
  del directorio que lo contiene. Si hay un marcador `.git` en ese punto o en un directorio
  superior, usa la raíz del worktree de Git. En otro caso, usa el directorio inicial.
- Se comprueba que la configuración esté dentro de la raíz tras resolver enlaces simbólicos. En
  comandos de lectura, una configuración ausente es `invalid-policy` y una ruta exterior es
  `incomplete`. `init` crea la configuración si su directorio existe y queda dentro de la raíz.
  Una ruta exterior o un directorio contenedor inexistente invalidan la invocación.
- Un número incorrecto de argumentos, un formato no admitido o una raíz vacía donde es obligatoria
  invalidan la invocación.

Como la búsqueda de la raíz asciende hasta la raíz del worktree de Git, usa una raíz explícita
(`valado check .`) cuando el directorio del ejemplo esté dentro de otro repositorio.

## Códigos de salida {#exit-status}

Para `init`, `config check`, `check`, `explain` y `policy diff`:

| Código | Significado                                                                                                                                                  |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `0`    | Operación completada: política con resultado `pass`, comparación completada aunque no sea equivalente o archivo de `init` creado.                            |
| `1`    | Resultado distinto de `pass`: `violation`, `incomplete` o `invalid-policy`. Incluye un ID no observado por `explain` o un lado de la comparación sin `pass`. |
| `2`    | Invocación inválida, formato no admitido, ID de hallazgo mal formado, fallo de raíz o destino de `init`, o fallo de ejecución/salida de la CLI.              |

Con el código de salida `2`, la CLI escribe un mensaje breve y seguro en la salida de error, como
`valado: invalid invocation`. No emite un resultado estructurado.

## Formatos de salida {#output-formats}

El texto es para personas. No es un contrato para herramientas y puede cambiar.

JSON es el contrato para herramientas. Es JSON canónico RFC 8785 con un salto de línea final. El
orden de los campos es canónico, no el orden original. Los resultados de análisis y comparación de
políticas incluyen `apiVersion`, `kind`, `result`, `summary` y `findings`. Los arrays siempre
aparecen como arrays. `policyHash`, `config`, `report`, `equivalent`, `explanation` y los fragmentos
de cambios se omiten cuando no están disponibles.

Los resultados de análisis (`config check`, `check` y `explain`) usan estos campos con recuentos
exactos. `PolicyDiffResult` usa `summary.changes` y `summary.truncated` en su lugar.
`GuardResult` tiene los campos propios que se describen más adelante y no incluye `summary` en el
nivel superior.

| Campo           | Significado                                                           |
| --------------- | --------------------------------------------------------------------- |
| `units`         | Unidades distintas de código propio analizadas.                       |
| `edges`         | Relaciones distintas de dependencia directa.                          |
| `violations`    | Incumplimientos contados antes de limitar la lista.                   |
| `incomplete`    | Hallazgos de evidencia incompleta contados antes de limitar la lista. |
| `invalidPolicy` | Hallazgos de política inválida contados antes de limitar la lista.    |
| `truncated`     | Verdadero si se omiten entradas de alguna lista.                      |

Las rutas de salida son relativas al repositorio. La raíz seleccionada es la unidad lógica `.`
cuando es un paquete analizado o un destino del proyecto. Puede aparecer en recuentos de unidades,
cobertura de componentes, solapamientos, hallazgos y evidencia del destino en `explain`. Una
ubicación de archivo nunca usa `.`. La salida nunca contiene rutas absolutas, valores del entorno,
texto bruto del parser ni trazas de dependencias aceptadas.

## `init` {#init}

`valado init [root] [--config <file>]` crea un archivo de política inicial genérico solo si la ruta
no existe. El directorio contenedor debe existir y quedar dentro de la raíz. Nunca sobrescribe un
archivo existente, tampoco un enlace simbólico. `init` no crea configuración de CI, reglas de
responsables, configuración del proveedor ni ramas.

`init` no descubre ni valida adaptadores. Edita la
[política inicial](/es/reference/policy/#manifest-location-and-schema-pin) para declarar componentes
y reglas. Después, ejecuta el análisis con el adaptador elegido. `config check` y `check` comprueban
que el adaptador esté preparado. La inicialización puede preparar un directorio vacío, pero no
analiza el proyecto. `--hooks` muestra instrucciones para configurar los hooks por separado. Nunca
los instala.

## `config check` {#config-check}

`valado config check` valida la política, su compatibilidad con el adaptador y su aplicabilidad.
No evalúa si las dependencias ordinarias están permitidas o denegadas. Su `result` es `pass`,
`incomplete` o `invalid-policy`, nunca `violation`.

Un análisis completado sin diagnósticos incluye un `report` con evidencia de aplicabilidad. También
lo incluye cuando los hallazgos de aplicabilidad o capacidades producen `invalid-policy`.

| Campo        | Significado                                                                                                                                                   |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `components` | Componentes ordenados por nombre, con tipo, recuentos de unidades de origen y destino, coincidencias de importación exacta y regla de origen cuando es única. |
| `overlaps`   | Unidades de código que coinciden con varios componentes de rutas, con los nombres de esos componentes.                                                        |
| `contexts`   | Modo `inferred` o `declared`, con recuentos exactos y listas acotadas de valores.                                                                             |
| `coverage`   | Unidades de origen sin clasificar, destinos del proyecto sin clasificar y orígenes con varias reglas aplicables.                                              |

Un resultado `pass` confirma que la política es válida y compatible con el adaptador seleccionado.
No demuestra que las dependencias del código cumplan la política.

## `check` {#check}

`valado check` evalúa dependencias directas verificadas según la política compilada. Su `result` es
`pass`, `violation`, `incomplete` o `invalid-policy`. La precedencia es `invalid-policy`, después
`incomplete` y después `violation`.

Los hallazgos solo reciben un `id` tras la compilación semántica. El ID es `f1_` seguido de 64
caracteres hexadecimales en minúscula. Los hallazgos se deduplican y ordenan por ID. Los fallos de
destino o manifiesto previos a la compilación y los fallos de descripción del adaptador no tienen
ID.

Un hallazgo puede incluir estos campos:

| Campo        | Significado                                                            |
| ------------ | ---------------------------------------------------------------------- |
| `state`      | Estado del hallazgo.                                                   |
| `code`       | Código estable para herramientas en formato `lower-kebab`.             |
| `message`    | Mensaje fijo y seguro.                                                 |
| `location`   | Ruta relativa al repositorio, línea mayor que cero y columna opcional. |
| `source`     | `unit`, `component` o ambos.                                           |
| `dependency` | `id` y `kind` (`project`, `external` o `standard-library`).            |
| `rule`       | ID de la regla seleccionada.                                           |
| `capability` | Nombre de la capacidad que regula la dependencia, si corresponde.      |
| `context`    | Valor de contexto observado, si corresponde.                           |

Un resultado `pass` tiene un array `findings` vacío y no emite trazas de dependencias aceptadas.

## `explain` {#explain}

`valado explain <finding-id> [root] --config <file>` interpreta el ID antes de resolver el destino y
repite el análisis completo de `check`. El ID no restringe los archivos, paquetes, dependencias ni
el alcance del adaptador. No utiliza resultados guardados.

- Un ID mal formado, argumentos incorrectos o un formato no admitido producen el código de salida
  `2`.
- Una ejecución completada que observa el hallazgo devuelve `violation`, un hallazgo y un objeto
  `explanation`.
- Una ejecución completada sin ese hallazgo devuelve `incomplete` con el hallazgo fijo
  `finding-not-observed` y el código de salida `1`.
- Una ejecución bloqueada conserva `invalid-policy` o `incomplete` con la evidencia que la bloquea.
  `explain` nunca presenta un hallazgo antiguo como un resultado `pass`.

El objeto `explanation` contiene información segura de la misma decisión del evaluador:

| Campo      | Significado                                                                                                         |
| ---------- | ------------------------------------------------------------------------------------------------------------------- |
| `source`   | Unidad de origen, componentes coincidentes y, si procede, valor y modo del contexto y pertenencia a su declaración. |
| `rule`     | ID de regla, componente de origen, tipo, descripciones de destinos permitidos y tipos permitidos.                   |
| `target`   | Unidad destino del proyecto si existe, tipo de dependencia y componentes coincidentes.                              |
| `decision` | `allowed`, `denied` o `unclassified-target`, con evidencia de capacidad o excepción activa si corresponde.          |

Nunca se emite el texto del motivo, responsable o referencia de capacidades y excepciones.

## `policy diff` {#policy-diff}

`valado policy diff <base-root> <candidate-root>` exige exactamente dos raíces explícitas no vacías.
`--base-config` parte de la raíz base y `--candidate-config` de la candidata. Cada opción usa
`valado.yaml` por defecto y debe quedar dentro de su raíz.

El comando nunca ejecuta Git ni compara código fuente o los bytes de los archivos YAML. Valida
cada lado con el mismo proceso que `config check` y después compara el significado de las políticas.
Los comentarios y el orden de las claves son irrelevantes.

Una comparación completada devuelve `result: "pass"`, ambos hashes de política y `equivalent`.
Devuelve el código de salida `0` incluso si `equivalent` es `false`. Si un lado no devuelve `pass`,
produce `invalid-policy` o `incomplete` con hallazgos que indican a qué lado corresponden. Omite
`equivalent` y devuelve `changes: []`. Prevalece `invalid-policy` sobre `incomplete`. Una
comparación sin `pass` devuelve el código de salida `1`.

Los cambios usan estas entidades: `limits`, `contexts`, `component`, `rule`, `allow-entry`,
`capability` y `exception`. Cada cambio tiene `action` (`added`, `removed` o `changed`), `entity`,
`identity` y solo los fragmentos seguros `before`/`after` aplicables. El texto del motivo,
responsable y referencia de capacidades y excepciones solo aparece como huellas SHA-256.

## `guard` {#guard}

`valado guard [root] --base <commit> (--candidate <commit> | --staged)` compara una base aprobada
con la revisión candidata completa guardada en un commit o con el índice preparado por quien lo
invoca. La raíz debe ser la raíz canónica del worktree de Git. Ambos commits deben indicarse con sus
ID de objeto completos. Los objetos necesarios y la ascendencia de la base deben estar disponibles
localmente. La comprobación no ejecuta fetch.

Usa el mismo adaptador, los mismos proyectos y un `--config` dentro de la raíz en ambas
instantáneas. Repite `--control <file>` para los archivos concretos que controlan la llamada o la
invocación, con rutas relativas al repositorio. Quien invoca el comando debe aportar identidades y
controles de confianza. El contenido candidato no puede aprobarse a sí mismo ni elegir una base más
permisiva.

Go exige las cuatro opciones del contexto nativo esperado: `--go-version`, `--goos`, `--goarch` y
`--cgo` (`0` o `1`). Describen el trabajo nativo real admitido, no una configuración de compilación
cruzada. TypeScript usa el contexto del adaptador compatible instalado y rechaza las opciones
exclusivas de Go. Consulta las
[invocaciones completas](/es/guides/workflow/#check-the-submitted-revision-in-ci).

| Clasificación     | Significado                                                                                   |
| ----------------- | --------------------------------------------------------------------------------------------- |
| `implementation`  | Política equivalente y controles implicados en la comprobación sin cambios.                   |
| `policy-proposal` | Cambio semántico de política que solo modifica la ruta de la política seleccionada.           |
| `control-change`  | Política equivalente con cambios en los controles implicados en la comprobación.              |
| `mixed-change`    | Cambio semántico de política junto con cualquier otra ruta modificada. Nunca devuelve `pass`. |
| `unknown`         | Faltan datos necesarios. No puede determinarse si está listo.                                 |

La clasificación usa el cambio acumulado entre la base y la candidata. Separar los commits no divide
un cambio mixto. La candidata puede superar `check` con una política más permisiva mientras guard
rechaza la combinación. Los comentarios y el formato YAML por sí solos no cambian el significado de
la política.

`GuardResult` incluye `apiVersion`, `kind`, `result`, `findings`, las identidades de las
instantáneas (`base`, `candidate`), `classification`, `context`, `paths`, `policy`, `controls` y
`candidateImpact` cuando están disponibles. Sus campos de decisión son:

| Campo                | Significado                                                                                                                                        |
| -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| `technicalReady`     | Contexto verificado, base válida, candidata que supera todas las comprobaciones y sin rechazo por cambio mixto.                                    |
| `proposalReviewable` | Propuesta que solo cambia la política, compilada de forma estricta y con el impacto completo en el código actual. El código aún puede incumplirla. |
| `reviewRequired`     | Las reglas de gobierno de políticas o controles exigen una revisión independiente. No registra aprobación.                                         |

El código de salida **0** indica que el cambio está técnicamente listo. Una propuesta lista que
solo cambia la política puede devolver **0** con `reviewRequired: true`. El código **1** conserva
resultados mixtos, inválidos, fallidos o incompletos. Una propuesta completa de política futura
puede estar lista para revisión con el código **1** sin estar lista para adoptarse. Los fallos de
invocación, salida o ejecución irrecuperable devuelven **2**. No hay un código de salida específico
para la aprobación. Ninguno de estos campos demuestra aprobación humana ni CI obligatorio.

## Hooks gestionados {#managed-hooks}

`hooks setup` acepta `--base`, `--config`, `--adapter`, `--project` de TypeScript, `--control`
repetible y `--yes`. Valida la base, que debe ser un commit antecesor, y la política seleccionada.
Explica el alcance y exige confirmación o `--yes`. La configuración no interactiva sin
consentimiento no escribe nada. El directorio de hooks predeterminado compartido afecta a todos los
worktrees vinculados. La configuración rechaza hooks ajenos existentes, hooks nativos configurados y
valores personalizados de `core.hooksPath`.

El lanzador generado ejecuta `hooks check --receipt-sha256 <digest>`. La ejecución valida el recibo
gestionado exacto y el ejecutable. Después comprueba el índice preparado completo con la base, la
política y el contexto de análisis fijados. No acepta sustituir la base, el adaptador ni la
selección de proyectos. Los cambios sin preparar no forman parte de la evidencia candidata.

`hooks remove [root]` también exige confirmación o `--yes`. Solo elimina el par exacto de archivos
creados por Valado si no se ha modificado. Si no existen, no hace cambios. Rechaza archivos ajenos,
parciales o modificados. Los hooks gestionados ofrecen información local y se pueden omitir.
Consulta las [responsabilidades del flujo de trabajo](/es/guides/workflow/).

## Ejemplo paso a paso: `examples/go` {#worked-example-examplesgo}

Desde la raíz del repositorio de Valado:

```sh kind="commands"
valado config check examples/go
valado check examples/go --format json
```

La política es válida, pero `domain` importa `platform` de forma intencional. La configuración
supera la validación. La comprobación de dependencias detecta un incumplimiento y devuelve el código
de salida **1**. Consulta la
[salida completa, la explicación y la corrección](/es/guides/findings/). Después,
[compara la política flexibilizada](/es/guides/policy-diff/).

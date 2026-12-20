---
title: Integra las comprobaciones en tu flujo de trabajo
description: Comprueba cambios exactos respecto a una base de confianza, usa hooks locales gestionados y exige CI y revisión independientes.
sidebar:
  label: Flujo de trabajo y CI
---

## Da al agente una tarea concreta {#give-the-agent-a-concrete-task}

Incluye la política y exige una comprobación tras el cambio. Este ejemplo selecciona Go:

```text kind="code" title="Instrucciones para el agente"
Implement the requested change within the declared architectural boundaries.
Run valado config check . --adapter go and valado check . --adapter go.
Use findings to repair the implementation.
Report an architectural conflict instead of weakening permissions to obtain a pass.
Submit a policy-only proposal for independent review when the architecture must change.
Report the result and any incomplete analysis.
```

Para TypeScript, usa `--adapter typescript` y la misma selección de proyectos en cada comando. Las
instrucciones expresan la intención. Una comprobación independiente debe verificar qué se ejecutó
realmente sobre la revisión enviada. La [skill de políticas](/es/guides/agent-skill/) opcional ayuda
al agente a crear y revisar la política.

## Detecta problemas antes con un hook local de Git {#use-a-local-git-hook-for-early-feedback}

Desde la raíz del worktree de Git, elige un commit antecesor aprobado como `APPROVED_BASE`. Asigna a
esa variable su ID de objeto completo a partir del historial revisado del repositorio. La
configuración valida la política de esa base y registra el contexto de análisis seleccionado:

```sh kind="commands"
valado hooks setup . --base "$APPROVED_BASE" --adapter go
```

Para un repositorio TypeScript con un tsconfig raíz, usa esta alternativa:

```sh kind="commands"
valado hooks setup . --base "$APPROVED_BASE" --adapter typescript --project tsconfig.json
```

La configuración explica la base, la política, el contexto y el alcance del directorio compartido
antes de pedir consentimiento. Usa `--yes` solo para consentir expresamente una configuración no
interactiva. `valado init --hooks` solo explica cómo configurar los hooks por separado. Nunca los
instala.

El directorio de hooks predeterminado compartido afecta a todos los worktrees vinculados. La
configuración rechaza un hook pre-commit ajeno, hooks nativos configurados o un valor personalizado
de `core.hooksPath`. Conserva esos hooks y la configuración de Git.

El lanzador generado pasa a `hooks check` el hash exacto del recibo. La ejecución comprueba el
índice preparado completo con la base, la política, el adaptador y el contexto fijados en el recibo.
Ignora los cambios sin preparar y no acepta sustituir la base ni las opciones de proyecto. Debe
seguir disponible una instalación compatible de TypeScript. Los cambios de compatibilidad de las
herramientas exigen quitar los hooks y configurarlos de nuevo de forma deliberada. Los archivos
gestionados modificados o ambiguos se rechazan y requieren revisión del operador. No hay reparación
automática ni avance automático de la base.

Elimina el par exacto de archivos gestionados sin modificar, con consentimiento:

```sh kind="commands"
valado hooks remove .
```

El envío local puede admitir para su discusión una propuesta completa y revisable que solo cambie
la política, aunque aún no esté lista para adoptarse. Los resultados mixtos o incompletos siguen
bloqueados. Los hooks se pueden desactivar u omitir, por lo que ofrecen información temprana junto
con CI independiente.

## Comprueba la revisión enviada en CI {#check-the-submitted-revision-in-ci}

Prepara un comprobador compatible de confianza y los archivos y dependencias que necesita
[Go](/es/adapters/go/#prepare-local-evidence) o
[TypeScript](/es/adapters/typescript/#prepare-source-inputs). Ejecuta guard desde la raíz canónica
del worktree de Git. Ambas instantáneas usan el mismo adaptador, la misma política y la misma
selección de proyectos.

Los siguientes comandos son plantillas de CI. La configuración de confianza del trabajo debe
aportar:

- `APPROVED_BASE`: el ID de objeto completo del commit base aprobado de forma independiente.
- `CANDIDATE_COMMIT`: el ID de objeto completo del commit de la revisión exacta que se evalúa.
- `CHECK_CONTROL`: un archivo existente que controla el pipeline o la invocación, con una ruta
  relativa al repositorio. Repite `--control` para los demás controles reales.
- Para Go, `EXPECTED_GO_VERSION`, `EXPECTED_GOOS`, `EXPECTED_GOARCH` y `EXPECTED_CGO`: el contexto
  nativo fijado para el trabajo, con CGO expresado como `0` o `1`.

Un nombre de rama, la base de comparación del proveedor o un valor elegido por la candidata no son
automáticamente una base aprobada. Ambos commits y su ascendencia deben estar disponibles
localmente. Guard no ejecuta fetch, no instala dependencias ni avanza la base.

Para Go:

```sh kind="commands"
valado guard . --base "$APPROVED_BASE" --candidate "$CANDIDATE_COMMIT" \
  --adapter go --config valado.yaml --control "$CHECK_CONTROL" \
  --go-version "$EXPECTED_GO_VERSION" --goos "$EXPECTED_GOOS" \
  --goarch "$EXPECTED_GOARCH" --cgo "$EXPECTED_CGO" --format json
```

Los valores esperados de Go describen el trabajo nativo real admitido. No solicitan compilación
cruzada. Para TypeScript con un tsconfig raíz:

```sh kind="commands"
valado guard . --base "$APPROVED_BASE" --candidate "$CANDIDATE_COMMIT" \
  --adapter typescript --project tsconfig.json --config valado.yaml \
  --control "$CHECK_CONTROL" --format json
```

Selecciona los proyectos reales del repositorio si son distintos. TypeScript rechaza las opciones
exclusivas de Go. Usa `--staged` en lugar de `--candidate` para comparar el índice local exacto con
los mismos datos de confianza.

Exige el resultado completo en cada cambio al que se aplique y propaga los códigos de salida
distintos de cero. Un `check` correcto de la candidata por sí sola no sustituye a guard: un cambio
acumulado de código junto con una flexibilización semántica de la política es `mixed-change` y
devuelve **1**, aunque la candidata cumpla la política flexibilizada.

## Configura cuándo se bloquea la integración {#make-enforcement-a-repository-decision}

Un trabajo fallido bloquea la adopción solo si el repositorio lo exige de forma independiente en el
destino protegido y restringe las vías para omitirlo. Protege la base, la invocación del
comprobador, los controles y la autoridad para revisar la política al margen de los cambios de la
candidata. Evalúa la revisión exacta que se adoptará y exige nuevos resultados tras cualquier
cambio.

Quien usa Valado es responsable de la configuración de CI, las comprobaciones obligatorias, las
reglas de protección, la revisión independiente y la separación de credenciales. Un hook local o un
resultado correcto de la CLI no demuestra ninguna de esas configuraciones. El agente de programación
no debe obtener aprobación de la política por el mero hecho de enviar una segunda propuesta.
Siguen siendo necesarias las demás pruebas, revisiones de código y comprobaciones de seguridad.

## Revisa también los cambios de política {#review-policy-changes-as-well}

La [comparación semántica de políticas](/es/guides/policy-diff/) muestra los permisos modificados.
Una comparación completada con diferencias devuelve **0**, así que inspecciona `equivalent` y
`changes`. Guard también clasifica los cambios de política y de los controles implicados en la
comprobación entre instantáneas completas.

Una propuesta lista que solo cambie la política puede tener `technicalReady: true`,
`proposalReviewable: true`, `reviewRequired: true` y devolver **0**. Sigue necesitando aprobación
arquitectónica independiente. Una propuesta completa de política futura cuyo código no cumpla esa
política puede ser revisable con el código **1**, pero no puede adoptarse como estado final
correcto. Ningún campo que indique preparación técnica o posibilidad de revisión registra
aprobación.

Inicia una propuesta que solo cambie la política desde la base aprobada, sin cambios de código.
Adopta solo estados que superen las comprobaciones. Si un traslado necesita permisos intermedios,
revisa primero un cambio acotado solo de política que lo permita, después el traslado solo de código
y, por último, un cambio solo de política que restrinja los permisos. Si no hay una secuencia
segura, devuelve la decisión arquitectónica a su responsable. Consulta la
[referencia de guard](/es/reference/cli/#guard).

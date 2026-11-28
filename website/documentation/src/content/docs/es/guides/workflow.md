---
title: Comprueba cada revisión
description: Usa instrucciones al agente, hooks locales y CI obligatorio sin confundir información con control de integración.
sidebar:
  label: Flujo de trabajo y CI
---

## Da al agente una tarea concreta {#give-the-agent-a-concrete-task}

Incluye la política y exige una comprobación tras el cambio. Por ejemplo:

```text
Implementa el cambio dentro de los límites arquitectónicos declarados.
Ejecuta valado config check . y valado check .
Usa los hallazgos para corregir la implementación.
No flexibilices permisos arquitectónicos sin una revisión independiente.
Informa del resultado y de cualquier análisis incompleto.
```

Las instrucciones comunican intención. No demuestran que se ejecutó el comando ni que la revisión
enviada cumple la política.

La [skill de políticas](/es/guides/agent-skill/) opcional ayuda a tu agente a crear y revisar la
política declarada.

## Obtén información con un hook local {#use-a-local-git-hook-for-early-feedback}

Un hook puede ejecutar `valado check .` antes de un commit. Mantén el binario disponible y comprueba
la raíz adecuada. El resultado ayuda a corregir un incumplimiento antes de la revisión.

Los hooks locales pueden faltar, desactivarse u omitirse. Ofrecen información, no una condición
independiente para integrar código.

## Comprueba la revisión en CI {#check-the-submitted-revision-in-ci}

En un repositorio Go preparado, con la herramienta local y sus dependencias disponibles, ejecuta:

```sh
valado config check .
valado check .
```

Evalúa la revisión enviada de forma independiente del informe del agente. Propaga las salidas
distintas de cero. No ocultes `incomplete` o `invalid-policy` tras un trabajo de CI aprobado.

El analizador usa evidencia local y desactiva la resolución de Go mediante red. Prepara las
dependencias antes del análisis. El [adaptador de Go](/es/adapters/go/) describe el contexto
seleccionado.

## Decide el control en el repositorio {#make-enforcement-a-repository-decision}

Un fallo de CI bloquea la integración solo si el repositorio exige esa comprobación en la rama
protegida y restringe las excepciones aplicables. Configúrala para evaluar la revisión que se
integrará.

Valado informa del resultado. La protección del repositorio controla la integración. Siguen siendo
necesarias las demás revisiones, pruebas y comprobaciones de seguridad.

## Revisa también la política {#review-policy-changes-as-well}

Ejecuta la [comparación semántica](/es/guides/policy-diff/) entre la política base revisada y la
candidata. Un cambio puede pasar tras flexibilizar permisos. La comparación completada sale con 0,
por lo que debes inspeccionar `equivalent` y `changes`.

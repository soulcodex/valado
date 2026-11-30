---
title: Integra las comprobaciones en tu flujo de trabajo
description: Combina instrucciones al agente, hooks locales y comprobaciones obligatorias en CI. Distingue los avisos de los controles que bloquean la integración.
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

Las instrucciones expresan tu intención. No demuestran que se haya ejecutado el comando ni que
la versión de código enviada cumpla la política.

La [skill de políticas](/es/guides/agent-skill/) opcional ayuda a tu agente a crear y revisar la
política declarada.

## Detecta problemas antes con un hook local {#use-a-local-git-hook-for-early-feedback}

Un hook puede ejecutar `valado check .` antes de un commit. Asegúrate de que el comando esté
disponible y ejecútalo sobre la raíz del repositorio que quieras comprobar. El resultado ayuda a
corregir un incumplimiento antes de la revisión.

Los hooks locales pueden faltar, desactivarse u omitirse. Ofrecen información, no una condición
independiente para integrar código.

## Comprueba la versión enviada en CI {#check-the-submitted-revision-in-ci}

En un repositorio Go preparado, con Go instalado y las dependencias disponibles, ejecuta:

```sh
valado config check .
valado check .
```

Comprueba la versión enviada sin depender del informe del agente. Haz que los códigos de salida
distintos de cero fallen también en CI. Un trabajo de CI no debe figurar como correcto si Valado
devuelve `incomplete` o `invalid-policy`.

El analizador usa evidencia local y desactiva la resolución de Go mediante red. Prepara las
dependencias antes del análisis. El [adaptador de Go](/es/adapters/go/) describe el contexto
seleccionado.

## Configura cuándo se bloquea la integración {#make-enforcement-a-repository-decision}

Un fallo de CI bloquea la integración solo si el repositorio exige esa comprobación en la rama
protegida y restringe las excepciones aplicables. Configúrala para evaluar la versión de código que
se integrará.

Valado informa del resultado. La protección del repositorio controla la integración. Siguen siendo
necesarias las demás revisiones, pruebas y comprobaciones de seguridad.

## Revisa también la política {#review-policy-changes-as-well}

Ejecuta la [comparación semántica](/es/guides/policy-diff/) entre la política base revisada y la
candidata. Un cambio puede superar la comprobación tras flexibilizar los permisos. La comparación
completada devuelve el código de salida 0, por lo que debes inspeccionar `equivalent` y `changes`.

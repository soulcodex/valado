---
title: Revisa los permisos
description: Distingue entre corregir código y flexibilizar una regla. Compara el significado de dos políticas validadas.
sidebar:
  label: Cambios de política
---

## Un «pass» no cuenta toda la historia {#a-passing-check-is-not-the-whole-decision}

`valado-relaxed.yaml` añade dos permisos a `domain-is-pure`: el componente destino `platform` y el
tipo de dependencia `project`. El mismo código supera la comprobación:

```sh
valado check examples/go --config valado-relaxed.yaml
```

Resultado esperado: `pass`, código de salida **0**. No se corrigió la implementación. Cambió la
política.

## Compara el significado {#compare-policy-meaning}

Usa contextos equivalentes de adaptador y proyecto para la política base y la candidata. La
selección de análisis aporta evidencia. No añade permisos arquitectónicos a la comparación
semántica.

Desde la raíz del repositorio de Valado, con el código original del ejemplo:

```sh
valado policy diff examples/go examples/go   --base-config valado.yaml   --candidate-config valado-relaxed.yaml
```

Resultado esperado: `equivalent: false`, dos cambios `allow-entry` añadidos, código de salida **0**.

Valado valida ambas políticas y compara su significado. Los comentarios y el orden de las
claves YAML no crean cambios de permisos. El comando no ejecuta Git ni compara código fuente.

## Revisa la decisión arquitectónica {#review-the-architectural-choice}

Comprueba si la dependencia es intencional, quién decide sobre ella y si debe ser un permiso
permanente o una excepción limitada. Separa esa revisión de la implementación.

Flexibilizar una regla puede ser válido. La comparación hace visible la decisión, no impide que
evolucione la política.

## Usa la señal correcta {#use-the-right-signal-in-automation}

Una comparación completada devuelve el código de salida **0 aunque las políticas difieran**.
Inspecciona `equivalent` y los cambios cuando tu flujo exija aprobar cambios de política. El código
de salida no indica si las políticas son equivalentes.

Si alguna de las políticas devuelve `incomplete` o `invalid-policy`, la comparación devuelve el
código de salida **1**, omite `equivalent` y devuelve `changes: []`. Una invocación inválida
devuelve **2**.

Para comparar revisiones Git, proporciona dos copias preparadas como raíces explícitas. Valado no
las crea. La [referencia de la CLI](/es/reference/cli/#policy-diff) detalla campos y precedencias.

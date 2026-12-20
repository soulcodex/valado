---
title: Revisa los permisos modificados
description: Distingue entre corregir código y flexibilizar una regla. Compara el significado de dos políticas validadas.
sidebar:
  label: Cambios de política
---

## Un «pass» no cuenta toda la historia {#a-passing-check-is-not-the-whole-decision}

`valado-relaxed.yaml` añade dos permisos a `domain-is-pure`: el componente destino `platform` y el
tipo de dependencia `project`. El mismo código supera entonces la comprobación:

```sh kind="commands"
valado check examples/go --config valado-relaxed.yaml
```

Resultado esperado: `pass`, código de salida **0**. No se corrigió el código. Cambió la política.

## Compara el significado de las políticas {#compare-policy-meaning}

Usa los mismos contextos de adaptador y proyecto para la base y la candidata. La selección de
análisis aporta evidencia. No añade permisos arquitectónicos a la comparación semántica.

Desde la raíz del repositorio de Valado, con el código original del ejemplo:

```sh kind="commands"
valado policy diff examples/go examples/go --base-config valado.yaml \
  --candidate-config valado-relaxed.yaml
```

Resultado esperado: `equivalent: false`, dos cambios `allow-entry` añadidos, código de salida **0**.

Valado valida ambos lados y compara su significado. Los comentarios y el orden de las claves YAML
no crean cambios de permisos. El comando no ejecuta Git ni compara código fuente.

## Revisa la decisión arquitectónica {#review-the-architectural-choice}

Comprueba si la nueva dependencia es intencional, quién decide sobre ella y si debe ser un permiso
permanente o una excepción limitada. Separa esa revisión de la revisión de la implementación.

Flexibilizar una regla puede ser válido. La comparación hace visible la decisión, no impide que
evolucione la política.

## Usa la señal correcta en la automatización {#use-the-right-signal-in-automation}

Una comparación completada devuelve el código de salida **0 aunque las políticas difieran**.
Inspecciona `equivalent` y los cambios cuando tu flujo exija aprobar cambios de política. No uses el
código de salida de la comparación para decidir si las políticas son equivalentes.

Si algún lado devuelve `incomplete` o `invalid-policy`, la comparación devuelve el código de salida
**1**, omite `equivalent` y devuelve `changes: []`. Una invocación inválida devuelve **2**.

Para comparar revisiones Git distintas, proporciona dos copias preparadas como raíces explícitas.
Valado no las crea. La [referencia de la CLI](/es/reference/cli/#policy-diff) detalla los campos y
su precedencia.

## Comprueba código y política juntos {#check-code-and-policy-together}

Usa [guard](/es/reference/cli/#guard) cuando el cambio enviado incluya código y política. Compara el
cambio acumulado desde una base aprobada de confianza, no solo el último commit.

En la [estructura de repositorio mixto](/es/guides/project-boundaries/#separate-policies), añadir
una dependencia prohibida en `frontend/src/application/view.tsx` y permitir después ese destino en
`valado.yaml` produce estos resultados distintos:

| Operación                      | Resultado                                              |
| ------------------------------ | ------------------------------------------------------ |
| `check` de la candidata        | Supera la comprobación con la política flexibilizada.  |
| `policy diff`                  | Se completa con `equivalent: false`, código **0**.     |
| `guard` entre base y candidata | `mixed-change`, `technicalReady: false`, código **1**. |

Separar esos cambios en commits dentro de una misma propuesta no cambia el resultado. Una propuesta
solo de política debe modificar únicamente la ruta de la política seleccionada. Aunque esté
técnicamente lista, exige revisión independiente. Consulta la
[guía del flujo de trabajo](/es/guides/workflow/) para conocer los datos de confianza, los comandos
completos y los controles del repositorio.

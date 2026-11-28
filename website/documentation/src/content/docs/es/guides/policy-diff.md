---
title: Revisa los permisos
description: Distingue una corrección de código de una regla flexibilizada y compara políticas semánticas validadas.
sidebar:
  label: Cambios de política
---

## Un pase no explica toda la decisión {#a-passing-check-is-not-the-whole-decision}

`valado-relaxed.yaml` añade dos permisos a `domain-is-pure`: el componente destino `platform` y el
tipo de dependencia `project`. El mismo código pasa:

```sh
./bin/valado check examples/go --config valado-relaxed.yaml
```

Resultado esperado: `pass`, salida **0**. No se corrigió la implementación. Cambió la política.

## Compara el significado {#compare-policy-meaning}

Desde la raíz del repositorio de Valado, con el código original del ejemplo:

```sh
./bin/valado policy diff examples/go examples/go   --base-config valado.yaml   --candidate-config valado-relaxed.yaml
```

Resultado esperado: `equivalent: false`, dos cambios `allow-entry` añadidos, salida **0**.

Valado valida ambos lados y compara sus políticas semánticas. Los comentarios y el orden de las
claves YAML no crean cambios de permisos. El comando no ejecuta Git ni compara código fuente.

## Revisa la decisión arquitectónica {#review-the-architectural-choice}

Comprueba si la dependencia es intencional, quién decide sobre ella y si debe ser un permiso
permanente o una excepción limitada. Separa esa revisión de la implementación.

Flexibilizar una regla puede ser válido. La comparación hace visible la decisión, no impide que
evolucione la política.

## Usa la señal correcta {#use-the-right-signal-in-automation}

Una comparación completada sale con **0 aunque las políticas difieran**. Inspecciona `equivalent` y
los cambios cuando tu flujo exija aprobar cambios de política. La salida del comando no es un
control de equivalencia.

Si algún lado es `incomplete` o `invalid-policy`, la comparación sale con **1**, omite `equivalent`
y devuelve `changes: []`. Una invocación inválida sale con **2**.

Para comparar revisiones Git, proporciona dos copias preparadas como raíces explícitas. Valado no
las crea. La [referencia de la CLI](/es/reference/cli/#policy-diff) detalla campos y precedencias.

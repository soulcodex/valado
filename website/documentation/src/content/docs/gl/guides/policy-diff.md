---
title: Revisa os cambios de permisos
description: Distingue unha corrección do código dunha regra flexibilizada e compara políticas semánticas validadas.
sidebar:
  label: Cambios da política
---

## Unha comprobación que pasa non abonda para decidir {#a-passing-check-is-not-the-whole-decision}

O ficheiro `valado-relaxed.yaml` do exemplo engade dous permisos a `domain-is-pure`: o compoñente
de destino `platform` e o tipo de dependencia `project`. O mesmo código pasa entón a comprobación:

```sh
valado check examples/go --config valado-relaxed.yaml
```

Resultado esperado: `pass`, código de saída **0**. Non se corrixiu a implementación. Cambiou a
política.

## Compara o significado das políticas {#compare-policy-meaning}

Usa contextos de adaptador e proxecto coherentes na base e na candidata. A selección da análise
achega evidencia. Non engade permisos arquitectónicos á comparación semántica das políticas.

Desde a raíz da copia do repositorio, co código fonte orixinal do exemplo:

```sh
valado policy diff examples/go examples/go   --base-config valado.yaml   --candidate-config valado-relaxed.yaml
```

Resultado esperado: `equivalent: false`, dous cambios `allow-entry` engadidos, código de saída
**0**.

Valado valida ambos os lados e compara as proxeccións semánticas das políticas. Os comentarios e a
orde das claves YAML non producen cambios de permisos. O comando non chama a Git nin compara código
fonte.

## Revisa a decisión arquitectónica {#review-the-architectural-choice}

Pregunta se a nova dependencia é intencionada, quen ten a responsabilidade desa decisión e se debe
ser un permiso permanente ou unha excepción limitada. Separa esa revisión da revisión da
implementación.

Unha regra flexibilizada pode ser válida. A comparación busca facer visible a decisión, non
prohibir a evolución da política.

## Usa o sinal axeitado na automatización {#use-the-right-signal-in-automation}

Unha comparación completada devolve **0 mesmo cando as políticas difiren**. Comproba `equivalent`
e os cambios indicados cando o fluxo de traballo require aprobar os cambios da política. Non uses
o código de saída da comparación como condición de equivalencia.

Se algún dos lados é `incomplete` ou `invalid-policy`, a comparación devolve **1**, omite
`equivalent` e devolve `changes: []`. Unha invocación non válida devolve **2**.

Para revisións de Git distintas, achega dúas copias preparadas do repositorio como raíces
explícitas. Valado non crea esas copias. Consulta o
[contrato da CLI](/gl/reference/cli/#policy-diff) para coñecer os campos e a precedencia.

---
title: Integra as comprobacións no fluxo de traballo
description: Usa instrucións para axentes, comprobacións locais de Git e comprobacións obrigatorias en CI sen confundir orientación con aplicación obrigatoria.
sidebar:
  label: Fluxo de traballo e CI
---

## Dálle unha tarefa concreta ao axente {#give-the-agent-a-concrete-task}

Inclúe a política arquitectónica, o adaptador e os proxectos que se deben analizar. Require unha
comprobación despois do cambio. Este exemplo usa Go. Para TypeScript, usa `--adapter typescript`
e repite a mesma selección `--project` en cada comando:

```text
Implementa o cambio dentro dos límites arquitectónicos declarados.
Executa valado config check . --adapter go e valado check . --adapter go.
Usa os achados para corrixir a implementación.
Non flexibilices os permisos arquitectónicos sen unha revisión separada.
Informa do resultado e de calquera análise incompleta.
```

As instrucións comunican a intención. Non demostran que se executase o comando nin que a revisión
presentada cumpra a política.

A [skill de política](/gl/guides/agent-skill/) opcional axuda ao axente a crear e revisar a política
declarada.

## Usa un hook local de Git para obter información cedo {#use-a-local-git-hook-for-early-feedback}

Un hook pode executar `valado check . --adapter go` antes dun commit. Para TypeScript, usa
`--adapter typescript` e os mesmos `--project` que nas comprobacións locais. Mantén dispoñible
o binario e executa o comando coa raíz do repositorio prevista. O resultado axuda ao desenvolvedor
a corrixir un incumprimento antes da revisión.

Os hooks locais poden faltar, estar desactivados ou eludirse. Dan información, pero non son un
requisito de fusión independente.

## Comproba en CI a revisión presentada {#check-the-submitted-revision-in-ci}

Na copia de traballo do repositorio, prepara o adaptador e os datos locais da linguaxe que vas
analizar. Indica o mesmo adaptador nas comprobacións locais e en CI. Para Go:

```sh
valado config check . --adapter go
valado check . --adapter go
```

Avalía a revisión presentada de forma independente do informe do axente de programación. Propaga
os códigos de saída distintos de cero. Non ocultes `incomplete` ou `invalid-policy` tras un traballo
de CI que remata con éxito.

Prepara os datos do proxecto que require [Go](/gl/adapters/go/) ou
[TypeScript](/gl/adapters/typescript/). Para TypeScript, usa `--adapter typescript` e a mesma
selección `--project` nos dous comandos.

## Decide no repositorio como facer cumprir a política {#make-enforcement-a-repository-decision}

Un traballo de CI que falla só bloquea a integración cando o repositorio require esa comprobación
na rama protexida e restrinxe as excepcións que permiten eludila. Configura a comprobación
obrigatoria para avaliar a revisión que se vai fusionar.

Valado informa dos resultados. A protección do repositorio controla as fusións. As demais revisións
de código, probas e comprobacións de seguridade seguen sendo aplicables.

## Revisa tamén os cambios da política {#review-policy-changes-as-well}

Executa a [comparación semántica de políticas](/gl/guides/policy-diff/) entre as políticas base e
candidata revisadas co mesmo `--adapter` e cos mesmos `--project` usados nas comprobacións. Unha
candidata pode pasar despois de flexibilizar os seus permisos. A súa comparación devolve 0 cando se
completa, así que revisa `equivalent` e `changes` de forma explícita.

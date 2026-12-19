---
title: Integra as comprobacións no fluxo de traballo
description: Comproba os cambios exactos respecto dunha base de confianza, usa hooks locais xestionados e require CI e revisión independentes.
sidebar:
  label: Fluxo de traballo e CI
---

## Dálle unha tarefa concreta ao axente {#give-the-agent-a-concrete-task}

Inclúe a política e require unha comprobación despois do cambio. Este exemplo selecciona Go:

```text kind="code" title="Instrucións para o axente"
Implement the requested change within the declared architectural boundaries.
Run valado config check . --adapter go and valado check . --adapter go.
Use findings to repair the implementation.
Report an architectural conflict instead of weakening permissions to obtain a pass.
Submit a policy-only proposal for independent review when the architecture must change.
Report the result and any incomplete analysis.
```

Para TypeScript, usa `--adapter typescript` e a mesma selección de proxectos en cada comando.
As instrucións comunican a intención. A comprobación independente debe determinar que se executou
realmente sobre a revisión presentada. A [skill de política](/gl/guides/agent-skill/) opcional axuda
ao axente a crear e revisar políticas.

## Usa un hook local de Git para obter información cedo {#use-a-local-git-hook-for-early-feedback}

Desde a raíz da árbore de traballo de Git, escolle un commit antecesor aprobado como
`APPROVED_BASE`. Asigna a esa variable o seu ID de obxecto completo a partir do historial revisado
do repositorio. A configuración valida a política desa base e rexistra o contexto de análise
seleccionado:

```sh kind="commands"
valado hooks setup . --base "$APPROVED_BASE" --adapter go
```

Para un repositorio TypeScript cun tsconfig na raíz, usa esta alternativa:

```sh kind="commands"
valado hooks setup . --base "$APPROVED_BASE" --adapter typescript --project tsconfig.json
```

A configuración informa da base, da política, do contexto e do alcance do directorio compartido
antes de pedir consentimento. Usa `--yes` só para consentir expresamente unha configuración non
interactiva. `valado init --hooks` só explica como activar os hooks máis adiante. Nunca os instala.

O directorio de hooks compartido por defecto afecta a todas as árbores de traballo enlazadas.
A configuración rexeita un hook pre-commit alleo, hooks nativos configurados ou unha personalización
de `core.hooksPath`. Conserva eses hooks e a configuración de Git.

O lanzador xerado achega a `hooks check` o resumo criptográfico exacto do recibo. O comando
comproba o índice preparado completo coa base, a política, o adaptador e o contexto fixados no
recibo. Ignora os cambios sen preparar e non acepta substituír a base nin as opcións de proxecto.
Debe seguir dispoñible unha instalación compatible de TypeScript. Os cambios de compatibilidade
das ferramentas requiren eliminar e volver activar os hooks de forma deliberada. Os ficheiros
xestionados modificados ou ambiguos rexéitanse e requiren revisión por parte de quen os administra.
Non hai corrección automática nin avance automático da base.

Elimina o par xestionado exacto e sen cambios dando o teu consentimento:

```sh kind="commands"
valado hooks remove .
```

A comprobación local pode admitir para debate unha proposta completa e revisable só de política,
aínda que non estea preparada para a súa adopción. Os resultados mixtos ou incompletos seguen
bloqueados. Os hooks poden desactivarse ou eludirse, polo que achegan información cedo xunto coa CI
independente.

## Comproba en CI a revisión presentada {#check-the-submitted-revision-in-ci}

Prepara un comprobador compatible de confianza e os datos de
[Go](/gl/adapters/go/#prepare-local-evidence) ou
[TypeScript](/gl/adapters/typescript/#prepare-source-inputs) antes de comprobar. Executa guard desde
a raíz canónica da árbore de traballo de Git. Ambas as instantáneas usan a mesma selección de
adaptador, política e proxectos.

Os comandos seguintes son modelos para CI. A configuración de confianza do traballo debe achegar:

- `APPROVED_BASE`: o ID de obxecto completo do commit da base aprobada de forma independente.
- `CANDIDATE_COMMIT`: o ID de obxecto completo do commit da revisión exacta que se avalía.
- `CHECK_CONTROL`: un ficheiro existente de control do fluxo de CI ou da invocación, cunha ruta
  relativa ao repositorio. Repite `--control` para engadir outros controis reais.
- Para Go, `EXPECTED_GO_VERSION`, `EXPECTED_GOOS`, `EXPECTED_GOARCH` e `EXPECTED_CGO`: o contexto
  nativo fixado para o traballo, con CGO representado como `0` ou `1`.

Un nome de rama, unha base de comparación do provedor ou un valor elixido pola candidata non son
automaticamente unha base aprobada. Ambos os commits e a súa ascendencia deben estar xa
dispoñibles localmente. Guard non os descarga, non instala dependencias nin avanza a base.

Para Go:

```sh kind="commands"
valado guard . --base "$APPROVED_BASE" --candidate "$CANDIDATE_COMMIT" \
  --adapter go --config valado.yaml --control "$CHECK_CONTROL" \
  --go-version "$EXPECTED_GO_VERSION" --goos "$EXPECTED_GOOS" \
  --goarch "$EXPECTED_GOARCH" --cgo "$EXPECTED_CGO" --format json
```

Os valores esperados de Go describen o traballo nativo real admitido. Non solicitan unha
compilación cruzada. Para TypeScript cun tsconfig na raíz:

```sh kind="commands"
valado guard . --base "$APPROVED_BASE" --candidate "$CANDIDATE_COMMIT" \
  --adapter typescript --project tsconfig.json --config valado.yaml \
  --control "$CHECK_CONTROL" --format json
```

Selecciona os proxectos reais do repositorio se son distintos. TypeScript rexeita as opcións
exclusivas de Go. Usa `--staged` en vez de `--candidate` para comparar o índice local exacto cos
mesmos datos de confianza.

Require o resultado completo en cada cambio aplicable e propaga os códigos de saída distintos de
cero. Un `check` satisfactorio só da candidata non substitúe guard: un cambio de código acumulado
xunto cunha flexibilización semántica da política é `mixed-change` e remata con **1**, mesmo cando
a candidata cumpre a súa política flexibilizada.

## Decide no repositorio como facer cumprir a política {#make-enforcement-a-repository-decision}

Un traballo que falla só bloquea a adopción cando o repositorio require de forma independente ese
traballo no destino protexido e restrinxe as vías para eludilo. Protexe a base, a invocación do
comprobador, os controis e a autoridade para revisar políticas de forma independente dos cambios da
candidata. Avalía a revisión exacta que se vai adoptar e require novos resultados tras os cambios.

Quen usa Valado é responsable da configuración de CI, das comprobacións obrigatorias, das regras
de protección, da revisión independente e da separación de credenciais. Un hook local ou un
resultado satisfactorio da CLI non demostra ningunha desas configuracións. O axente de programación
non debe obter a aprobación da política polo simple feito de presentar unha segunda proposta.
As demais probas, revisións de código e comprobacións de seguridade seguen sendo aplicables.

## Revisa tamén os cambios da política {#review-policy-changes-as-well}

A [comparación semántica de políticas](/gl/guides/policy-diff/) revela os permisos modificados. Unha
comparación completada con políticas distintas remata con **0**, así que revisa `equivalent` e
`changes`. Guard tamén clasifica, entre as instantáneas completas, os cambios de política e dos
controis que interveñen na comprobación.

Unha proposta só de política preparada pode ter `technicalReady: true`, `proposalReviewable: true`,
`reviewRequired: true` e rematar con **0**. Segue necesitando unha aprobación arquitectónica
independente. Unha proposta futura completa que o código aínda non cumpre pode ser revisable co
código **1**, pero non se pode adoptar como estado final satisfactorio. Ningún campo de preparación
ou posibilidade de revisión rexistra a aprobación.

Parte da base aprobada para crear unha proposta só de política, sen cambios de implementación.
Adopta só estados satisfactorios. Cando un traslado require permisos intermedios, revisa primeiro
unha política ponte de alcance limitado, despois un traslado só de código e, por último, un
endurecemento só da política. Se non hai unha secuencia segura, devolve a decisión arquitectónica
á persoa responsable. Consulta a [referencia de guard](/gl/reference/cli/#guard).

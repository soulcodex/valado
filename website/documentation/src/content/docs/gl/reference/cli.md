---
title: CLI e resultados
description: Comandos exactos, resolución da raíz, envoltorios de resultados e códigos de saída.
---

Valado é unha CLI de políticas arquitectónicas cun núcleo de políticas independente da linguaxe e
adaptadores de análise. Go está integrado. TypeScript usa un adaptador externo opcional.
Comunica os resultados da política e remata cun código de saída que poden usar os scripts. O motor
avalía os permisos declarados. A configuración do repositorio determina se o resultado bloquea
unha fusión. Valado non modifica o código fonte nin configura as proteccións do repositorio.

## Instalación {#install}

[Instala Valado con cURL ou Homebrew](/gl/guides/installation/). Os exemplos supoñen que o comando
`valado` está no teu `PATH`. O adaptador de análise depende da súa cadea de ferramentas local e da
información sobre as dependencias.

## Invocación {#invocation}

```text kind="code" title="Sintaxe dos comandos"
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

O valor por defecto de `--format` é `text`. Só se aceptan `text` e `json`.
O valor por defecto de `--config` é `valado.yaml` na raíz seleccionada.

## Selección do adaptador e dos proxectos {#adapter-and-project-selection}

`config check`, `check`, `explain`, `policy diff`, `guard` e `hooks setup` aceptan `--adapter go`
ou `--adapter typescript` para esa invocación. Go é o valor por defecto. Repite a mesma selección en
cada comando. Valado non infire a linguaxe nin garda a selección do adaptador na política. `init`
non acepta `--adapter` nin `--project`.

TypeScript usa por defecto `tsconfig.json` da raíz e as súas referencias admitidas. A opción
repetible `--project <file>` substitúe esa selección por contextos de proxecto explícitos. As rutas
resólvense desde a raíz seleccionada. Go non acepta o selector de proxectos de TypeScript. O
manifesto non admite un array `projects`. Consulta o
[contrato de TypeScript](/gl/adapters/typescript/#choose-compiler-contexts).

A selección do adaptador determina a información sobre o código fonte. Non autoriza dependencias
nin fai que o motor de políticas infira o comportamento do compilador. Usa contextos de adaptador
e proxecto coherentes nas comprobacións e comparacións de políticas. Os adaptadores ausentes ou
incompatibles non provocan descargas nin o uso doutra linguaxe como alternativa.

## Resolución da raíz e da configuración {#root-and-config-resolution}

Estas regras describen `init`, `config check`, `check` e `explain`. `policy diff` usa dúas raíces
explícitas. Guard e os hooks xestionados requiren ademais a raíz da árbore de traballo de Git.

- Cun `[root]` explícito, Valado resolve ese directorio de forma canónica. Un `--config` relativo
  resólvese desde a raíz. Un `--config` absoluto só se acepta cando se resolve dentro da raíz.
- Sen `[root]`, Valado parte do directorio de traballo do proceso. Se se indica `--config`, o seu
  directorio pai é o punto de partida. Se existe un marcador `.git` nese punto ou nun dos seus
  antecesores, Valado usa a raíz da árbore de traballo de Git. En caso contrario, o directorio de
  partida é a raíz.
- A contención da configuración compróbase despois de resolver as ligazóns simbólicas. Nos
  comandos de lectura, unha configuración ausente é `invalid-policy` e unha ruta exterior á raíz
  é `incomplete`. `init` crea unha configuración ausente cando o seu directorio pai existe e
  permanece dentro da raíz. Unha ruta exterior ou un directorio pai ausente é unha invocación
  non válida.
- Un número de argumentos non válido, os formatos non admitidos e as raíces baleiras cando se
  require unha raíz son invocacións non válidas.

Como a busca da raíz ascende ata a raíz da árbore de traballo de Git, executa os exemplos cunha
raíz explícita (`valado check .`) cando o directorio do exemplo estea dentro dun repositorio
máis grande.

## Código de saída {#exit-status}

Para `init`, `config check`, `check`, `explain` e `policy diff`:

| Código | Significado                                                                                                                                                                                |
| ------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `0`    | Execución completada con éxito: unha comprobación de política satisfactoria, unha comparación de políticas completada (aínda que non sexan equivalentes) ou un ficheiro creado por `init`. |
| `1`    | Resultado de política completado e non satisfactorio: `violation`, `incomplete` ou `invalid-policy`, incluídos un ID non observado en explain ou un lado de diff non satisfactorio.        |
| `2`    | Invocación non válida, formato non admitido, ID de achado mal formado, calquera fallo no obxectivo ou destino de `init`, ou fallo de execución ou saída da CLI.                            |

Co código `2`, a CLI escribe unha mensaxe breve e segura na saída de erro estándar, como
`valado: invalid invocation`. Non imprime un envoltorio de resultados.

## Formatos de saída {#output-formats}

O texto está pensado para persoas. Non é un contrato para máquinas e pode cambiar.

JSON é o contrato para máquinas. É JSON canónico segundo RFC 8785 cun único salto de liña final.
A orde dos campos canonízase, polo que non é a orde de orixe. Os envoltorios de análise e de
comparación de políticas teñen `apiVersion`, `kind`, `result`, `summary` e `findings`. Os arrays
sempre están presentes como arrays. `policyHash`, `config`, `report`, `equivalent`, `explanation`
e os fragmentos de cambios omítense cando non están dispoñibles.

Os resultados da análise (`config check`, `check` e `explain`) usan estes campos de resumo con
recontos exactos. `PolicyDiffResult` usa no seu lugar `summary.changes` e `summary.truncated`.
`GuardResult` ten os seus propios campos, descritos máis abaixo, e carece de `summary` no nivel
superior.

| Campo           | Significado                                                      |
| --------------- | ---------------------------------------------------------------- |
| `units`         | Unidades distintas de código fonte propio analizadas.            |
| `edges`         | Arestas distintas de dependencia directa.                        |
| `violations`    | Incumprimentos da política contados antes do truncamento.        |
| `incomplete`    | Achados de información incompleta contados antes do truncamento. |
| `invalidPolicy` | Achados de política non válida contados antes do truncamento.    |
| `truncated`     | Verdadeiro cando unha lista conservada omite entradas.           |

As rutas do repositorio na saída son relativas ao repositorio. A raíz seleccionada do repositorio
é a unidade lóxica `.` cando é un paquete analizado ou un destino do proxecto. Pode aparecer nos
recontos de unidades, na cobertura de compoñentes, nos solapamentos, nos achados e na información
sobre o destino de explain. A localización dun ficheiro nunca usa `.`, e a saída nunca contén
unha ruta absoluta, un valor do contorno, texto sen procesar do analizador nin unha traza de
arestas de dependencia aceptadas.

## `init` {#init}

`valado init [root] [--config <file>]` crea un ficheiro inicial xenérico de política mediante
creación exclusiva. O directorio pai debe existir xa e permanecer dentro da raíz. Un ficheiro
existente, incluída unha ligazón simbólica, nunca se sobrescribe. `init` non crea artefactos de CI,
propiedade, provedores nin ramas.

`init` non descobre nin valida un adaptador. Edita a
[política inicial](/gl/reference/policy/#manifest-location-and-schema-pin) para declarar compoñentes
e regras e executa a análise co adaptador previsto. `config check` e `check` comproban se o
adaptador está preparado. A inicialización pode preparar un directorio baleiro, pero non analiza o
proxecto. `--hooks` imprime instrucións para configurar os hooks máis adiante. Nunca activa un hook.

## `config check` {#config-check}

`valado config check` valida a política, a compatibilidade do adaptador e a aplicabilidade da
política. Non avalía as arestas de dependencia ordinarias permitidas ou denegadas, polo que o seu
`result` é `pass`, `incomplete` ou `invalid-policy`, nunca `violation`.

Unha análise completada sen diagnósticos inclúe un `report` con información sobre a aplicabilidade.
O informe tamén está presente cando os achados de aplicabilidade ou de capacidades fan que o
resultado sexa `invalid-policy`.

| Campo        | Significado                                                                                                                                                                        |
| ------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `components` | Compoñentes declarados ordenados por nome, co tipo, os recontos de unidades de orixe e destino, o reconto de coincidencias de importación exacta e a regra de orixe cando é única. |
| `overlaps`   | Unidades de código fonte que coinciden con máis dun compoñente de rutas, cos nomes dos seus compoñentes.                                                                           |
| `contexts`   | Modo `inferred` ou `declared` con recontos exactos e listas de valores limitadas.                                                                                                  |
| `coverage`   | Unidades de código fonte e destinos do proxecto sen clasificar, e unidades con varias regras de orixe aplicables.                                                                  |

Un resultado satisfactorio significa que a política é válida e compatible co adaptador
seleccionado. Non significa que as dependencias do código fonte cumpran a política.

## `check` {#check}

`valado check` avalía as dependencias directas verificadas segundo a política compilada.
O seu `result` é `pass`, `violation`, `incomplete` ou `invalid-policy`.
A precedencia é `invalid-policy`, despois `incomplete` e despois `violation`.

Os achados só levan un `id` despois da compilación semántica. O ID é `f1_` seguido de 64 caracteres
hexadecimais en minúsculas. Elimínanse os achados duplicados por ID e ordénanse por ID. Os fallos
do obxectivo ou do manifesto anteriores á compilación e os fallos de descrición do adaptador non
teñen ID.

Un achado pode levar estes campos:

| Campo        | Significado                                                                  |
| ------------ | ---------------------------------------------------------------------------- |
| `state`      | Estado do achado.                                                            |
| `code`       | Código estable para máquinas en lower-kebab.                                 |
| `message`    | Mensaxe fixa e segura.                                                       |
| `location`   | Ruta relativa ao repositorio cun número de liña positivo e columna opcional. |
| `source`     | `unit` e/ou `component`.                                                     |
| `dependency` | `id` e `kind` (`project`, `external` ou `standard-library`).                 |
| `rule`       | ID da regra seleccionada.                                                    |
| `capability` | Nome da capacidade cando unha rexeu a aresta.                                |
| `context`    | Valor de contexto observado cando corresponda.                               |

Un resultado satisfactorio ten un array `findings` baleiro e ningunha traza de arestas aceptadas.

## `explain` {#explain}

`valado explain <finding-id> [root] --config <file>` analiza o ID antes de resolver o obxectivo e
despois volve executar a mesma análise completa de `check`. O ID nunca reduce os ficheiros,
paquetes ou arestas analizados nin o alcance do adaptador, e non se usa ningún resultado gardado.

- Os ID mal formados, un número de argumentos incorrecto e os formatos non admitidos rematan co
  código `2`.
- Unha execución completada co achado observado devolve `violation`, un achado e un obxecto
  `explanation`.
- Unha execución completada sen o achado devolve `incomplete` co achado fixo
  `finding-not-observed` e remata co código `1`.
- Unha execución bloqueada conserva `invalid-policy` ou `incomplete` coa información conservada
  que causou o bloqueo. Explain nunca afirma que un achado desactualizado superou a comprobación.

O obxecto `explanation` contén datos seguros da mesma decisión do avaliador:

| Campo      | Significado                                                                                                             |
| ---------- | ----------------------------------------------------------------------------------------------------------------------- |
| `source`   | Unidade de código fonte, compoñentes coincidentes e valor, modo e pertenza á declaración do contexto cando corresponda. |
| `rule`     | ID da regra, compoñente de orixe, tipo, descricións dos destinos permitidos e tipos permitidos.                         |
| `target`   | Unidade de destino do proxecto cando exista, tipo de dependencia e compoñentes coincidentes.                            |
| `decision` | `allowed`, `denied` ou `unclassified-target`, máis información da capacidade ou da excepción activa cando corresponda.  |

Nunca se emite o texto do motivo, do responsable nin da referencia das capacidades e excepcións.

## `policy diff` {#policy-diff}

`valado policy diff <base-root> <candidate-root>` require exactamente dúas raíces explícitas non
baleiras. `--base-config` resólvese desde a raíz base e `--candidate-config` desde a raíz candidata.
O valor por defecto de cada unha é `valado.yaml` e ambas deben permanecer dentro da súa raíz.

O comando nunca invoca Git, compara código fonte nin compara os bytes YAML sen procesar.
Valida cada lado mediante o mesmo proceso que `config check` e despois compara as políticas
semánticas. Os comentarios e a orde das claves son irrelevantes.

Unha comparación completada ten `result: "pass"`, os hashes de ambas as políticas e `equivalent`.
Remata co código `0` mesmo cando `equivalent` é `false`. Un lado non satisfactorio produce
`invalid-policy` ou `incomplete` con achados etiquetados polo lado, sen `equivalent` e con
`changes: []`. A precedencia é `invalid-policy` e despois `incomplete`. Un diff non satisfactorio
remata co código `1`.

Os cambios usan estes nomes de entidade: `limits`, `contexts`, `component`, `rule`, `allow-entry`,
`capability`, `exception`. Cada cambio ten `action` (`added`, `removed` ou `changed`), `entity`,
`identity` e só o fragmento seguro `before`/`after` que corresponda. O texto do motivo, do
responsable e da referencia das capacidades e excepcións só aparece como pegadas SHA-256.

## `guard` {#guard}

`valado guard [root] --base <commit> (--candidate <commit> | --staged)` compara unha base aprobada
coa candidata completa nun commit ou co índice preparado de quen o invoca. A raíz debe ser a raíz
canónica da árbore de traballo de Git. Ambos os commits deben indicarse cos seus ID de obxecto
completos. Os obxectos necesarios e a ascendencia da base deben estar xa dispoñibles localmente.
A comprobación non os descarga.

Usa o mesmo adaptador, os mesmos proxectos e o mesmo `--config` contido na raíz en ambas as
instantáneas. Repite `--control <file>` para controis concretos de quen invoca o comando ou da
invocación, con rutas relativas ao repositorio. Quen o invoca debe achegar identidades e controis
de confianza. O contido candidato non pode aprobarse a si mesmo nin elixir unha base máis permisiva.

Go require as catro opcións do contexto nativo esperado: `--go-version`, `--goos`, `--goarch` e
`--cgo` (`0` ou `1`). Describen o traballo nativo real admitido, non unha compilación cruzada.
TypeScript usa o contexto do adaptador compatible instalado e rexeita as opcións exclusivas de Go.
Consulta as [invocacións completas](/gl/guides/workflow/#check-the-submitted-revision-in-ci).

| Clasificación     | Significado                                                                                   |
| ----------------- | --------------------------------------------------------------------------------------------- |
| `implementation`  | Política equivalente e sen cambios nos controis que interveñen na comprobación.               |
| `policy-proposal` | Cambio semántico da política coa única modificación da ruta de política seleccionada.         |
| `control-change`  | Política equivalente con cambios nos controis que interveñen na comprobación.                 |
| `mixed-change`    | Cambio semántico da política xunto con calquera outra ruta modificada. Nunca é satisfactorio. |
| `unknown`         | Faltan datos necesarios. Non se pode determinar se está preparado.                            |

A clasificación usa o cambio acumulado entre a base e a candidata. Os commits separados non
dividen un cambio mixto. Unha comprobación da candidata pode pasar cunha política flexibilizada
mentres guard rexeita o conxunto. Os comentarios e o formato YAML por si sós non cambian o
significado da política.

`GuardResult` inclúe `apiVersion`, `kind`, `result`, `findings`, as identidades das instantáneas
(`base`, `candidate`), `classification`, `context`, `paths`, `policy`, `controls` e
`candidateImpact` cando están dispoñibles. Os seus campos de decisión son:

| Campo                | Significado                                                                                                                            |
| -------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `technicalReady`     | Contexto verificado, base válida, candidata con resultado completamente satisfactorio e sen rexeitamento por cambio mixto.             |
| `proposalReviewable` | Proposta só de política compilada de forma estrita e co impacto completo no código actual. O código pode aínda incumprir esa política. |
| `reviewRequired`     | A gobernanza da política ou dos controis require unha revisión independente. Non rexistra a aprobación.                                |

O código de saída **0** indica que está preparado tecnicamente. Unha proposta só de política pode
estar preparada e rematar con **0** e `reviewRequired: true`. O código **1** conserva os resultados
mixtos, non válidos, non satisfactorios ou incompletos. Unha proposta completa de política futura
pode ser revisable co código **1** sen estar preparada para a súa adopción. Os fallos de invocación,
saída ou execución irrecuperable rematan con **2**. Non hai un código de saída específico para a
aprobación. Ningún destes campos demostra aprobación humana nin unha comprobación obrigatoria en CI.

## Hooks xestionados {#managed-hooks}

`hooks setup` acepta `--base`, `--config`, `--adapter`, `--project` de TypeScript, `--control`
repetible e `--yes`. Valida a base nun commit antecesor e a política seleccionada, informa do
alcance e require confirmación ou `--yes`. A configuración non interactiva sen consentimento non
escribe nada. O directorio de hooks compartido por defecto afecta a todas as árbores de traballo
enlazadas. A configuración rexeita hooks alleos existentes, hooks nativos configurados e
personalizacións de `core.hooksPath`.

O lanzador xerado executa `hooks check --receipt-sha256 <digest>`. O comando valida o recibo
xestionado e o executable exactos. Despois comproba o índice preparado completo coa base, a
política e o contexto de análise fixados. Non acepta substituír a base nin a selección do adaptador
ou dos proxectos. Os cambios sen preparar non se usan como información da candidata.

`hooks remove [root]` tamén require confirmación ou `--yes` e só elimina o par exacto sen cambios
propiedade de Valado. Se non hai estado, a operación é idempotente. Rexéitase o estado alleo,
parcial ou modificado. Os hooks xestionados seguen sendo comprobacións locais que se poden eludir.
Consulta as [responsabilidades no fluxo de traballo](/gl/guides/workflow/).

## Exemplo explicado: `examples/go` {#worked-example-examplesgo}

Desde a raíz da copia do repositorio:

```sh kind="commands"
valado config check examples/go
valado check examples/go --format json
```

A política é válida, pero `domain` importa `platform` de forma deliberada. A comprobación da
configuración pasa. A comprobación de dependencias informa dun incumprimento e remata con **1**.
Consulta a [saída completa, a explicación e a corrección do código](/gl/guides/findings/) e despois
[compara a política flexibilizada](/gl/guides/policy-diff/).

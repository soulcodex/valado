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

```text
valado init [root] --adapter go|typescript [--config <file>]
valado config check [root] [--config <file>] [--format text|json]
valado check [root] [--config <file>] [--format text|json]
valado explain <finding-id> [root] [--config <file>] [--format text|json]
valado policy diff <base-root> <candidate-root> [--base-config <file>] \
  [--candidate-config <file>] [--format text|json]
```

O valor por defecto de `--format` é `text`. Só se aceptan `text` e `json`.
O valor por defecto de `--config` é `valado.yaml` na raíz seleccionada.

## Selección do adaptador e dos proxectos {#adapter-and-project-selection}

A inicialización require un adaptador explícito e gárdao en `analysis.adapter`. Os comandos de
análise ordinarios len esa selección. Un `--adapter go` ou `--adapter typescript` explícito
substitúea para esa invocación. Se se omite `analysis`, úsase Go. Valado non infire a linguaxe.

TypeScript usa por defecto `tsconfig.json` da raíz e as súas referencias admitidas. A opción
repetible `--project <file>` substitúe esa selección por defecto por contextos de proxecto
explícitos. As rutas resólvense desde a raíz seleccionada. Go non acepta o selector de proxectos de
TypeScript. O manifesto non admite un array `projects`. Consulta o
[contrato de TypeScript](/gl/adapters/typescript/#choose-compiler-contexts).

A selección do adaptador determina a información sobre o código fonte. Non autoriza dependencias
nin fai que o motor de políticas infira o comportamento do compilador. Usa contextos de adaptador
e proxecto coherentes nas comprobacións e comparacións de políticas. Os adaptadores ausentes ou
incompatibles non provocan descargas nin o uso doutra linguaxe como alternativa.

## Resolución da raíz e da configuración {#root-and-config-resolution}

- Cun `[root]` explícito, Valado resolve ese directorio de forma canónica. Un `--config` relativo
  resólvese desde a raíz. Un `--config` absoluto só se acepta cando se resolve dentro da raíz.
- Sen `[root]`, Valado parte do directorio de traballo do proceso. Se se indica `--config`, o seu
  directorio pai é o punto de partida. Se existe un marcador `.git` nese punto ou nun dos seus
  antecesores, Valado usa o nivel superior da árbore de traballo de Git como raíz. En caso
  contrario, o directorio de partida é a raíz.
- A contención da configuración compróbase despois de resolver as ligazóns simbólicas. Nos
  comandos de lectura, unha configuración ausente é `invalid-policy` e unha ruta exterior á raíz
  é `incomplete`. `init` crea unha configuración ausente cando o seu directorio pai existe e
  permanece dentro da raíz. Unha ruta exterior ou un directorio pai ausente é unha invocación
  non válida.
- Un número de argumentos non válido, os formatos non admitidos e as raíces baleiras cando se
  require unha raíz son invocacións non válidas.

Como a busca da raíz ascende ata o nivel superior da árbore de traballo de Git, executa os exemplos
cunha raíz explícita (`valado check .`) cando o directorio do exemplo estea dentro dun repositorio
máis grande.

## Código de saída {#exit-status}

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
A orde dos campos canonízase, polo que non é a orde de orixe. Cada envoltorio JSON ten
`apiVersion`, `kind`, `result`, `summary` e `findings`. Os arrays sempre están presentes como
arrays. `policyHash`, `config`, `report`, `equivalent`, `explanation` e os fragmentos de cambios
omítense cando non están dispoñibles.

Os resultados da análise (`config check`, `check` e `explain`) usan estes campos de resumo con
recontos exactos. `PolicyDiffResult` usa no seu lugar `summary.changes` e `summary.truncated`.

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

`valado init [root] --adapter go|typescript [--config <file>]` crea un ficheiro inicial de política
mediante creación exclusiva. O directorio pai debe existir xa e permanecer dentro da raíz.
Un ficheiro existente, incluída unha ligazón simbólica, nunca se sobrescribe. `init` non crea
artefactos de CI, propiedade, provedores nin ramas.

`init` comproba que o adaptador seleccionado está dispoñible e preparado antes de escribir. Se
falta ou é incompatible, o destino queda intacto. Instala o adaptador por separado.

O [manifesto inicial](/gl/reference/policy/#manifest-location-and-schema-pin) rexistra
`analysis.adapter`. Edita os seus compoñentes e regras antes de comprobar unha base de código
existente. A inicialización pode preparar un directorio baleiro, pero non analiza o proxecto.

## `config check` {#config-check}

`valado config check` valida a política, a compatibilidade do adaptador e a aplicabilidade da
política. Non avalía as arestas de dependencia ordinarias permitidas ou denegadas, polo que o seu
`result` é `pass`, `incomplete` ou `invalid-policy`, nunca `violation`.

Unha análise completada sen diagnósticos inclúe un `report` con información sobre a aplicabilidade.
O informe tamén está presente cando os achados de aplicabilidade ou de capacidades fan que o
resultado sexa `invalid-policy`.

| Campo        | Significado                                                                                                                                                                                                 |
| ------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `components` | Compoñentes declarados ordenados por nome, co tipo, os recontos de unidades de orixe e destino, o reconto de coincidencias de importación exacta e a regra de máxima prioridade seleccionada cando é única. |
| `overlaps`   | Unidades de código fonte que coinciden con máis dun compoñente de rutas, cos nomes dos seus compoñentes.                                                                                                    |
| `contexts`   | Modo `inferred` ou `declared` con recontos exactos e listas de valores limitadas.                                                                                                                           |
| `coverage`   | Unidades de código fonte sen clasificar, unidades de destino do proxecto sen clasificar e empates de prioridade máxima entre compoñentes.                                                                   |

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
| `rule`     | ID da regra, compoñente de orixe, prioridade, tipo, descricións dos destinos permitidos e tipos permitidos.             |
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

## Exemplo explicado: `examples/go` {#worked-example-examplesgo}

O exemplo ten un incumprimento intencionado. Desde a raíz do repositorio:

```sh
cd examples/go
valado config check .
```

```text
config check: pass
config: valado.yaml
policy: 6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28
summary: units=3 edges=4 violations=0 incomplete=0 invalid-policy=0 truncated=false
report:
  components:
  - domain kind=paths source-units=1 target-units=1 import-matches=0 selected-rule=domain-is-pure
  - infrastructure kind=paths source-units=1 target-units=0 import-matches=0 selected-rule=infrastructure-uses-declared-components
  - platform kind=paths source-units=1 target-units=1 import-matches=0 selected-rule=platform-is-pure
  overlaps: count=0
  contexts: mode=inferred inferred-count=0 inferred=[] declared-count=0 declared=[] observed-count=0 observed=[] dormant-count=0 dormant=[] undeclared-count=0 undeclared=[]
  coverage:
    unclassified-source-units: count=0 units=[]
    unclassified-target-units: count=0 units=[]
    tied-source-units: count=0 units=[]
findings: none
```

```sh
valado check .
```

```text
check: violation
config: valado.yaml
policy: 6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28
summary: units=3 edges=4 violations=1 incomplete=0 invalid-policy=0 truncated=false
findings:
- violation dependency-not-allowed: the dependency is not allowed
  id: f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e
  source: internal/domain (domain)
  dependency: example.com/valado-example/internal/platform (project)
  rule: domain-is-pure
  at internal/domain/order.go:7
```

A forma JSON canónica do mesmo resultado é:

```json
{
  "apiVersion": "valado.soulcodex.link/v1alpha1",
  "config": { "path": "valado.yaml" },
  "findings": [
    {
      "code": "dependency-not-allowed",
      "dependency": {
        "id": "example.com/valado-example/internal/platform",
        "kind": "project"
      },
      "id": "f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e",
      "location": { "line": 7, "path": "internal/domain/order.go" },
      "message": "the dependency is not allowed",
      "rule": "domain-is-pure",
      "source": { "component": "domain", "unit": "internal/domain" },
      "state": "violation"
    }
  ],
  "kind": "CheckResult",
  "policyHash": "6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28",
  "result": "violation",
  "summary": {
    "edges": 4,
    "incomplete": 0,
    "invalidPolicy": 0,
    "truncated": false,
    "units": 3,
    "violations": 1
  }
}
```

```sh
valado explain f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e .
```

```text
explain: violation
config: valado.yaml
policy: 6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28
summary: units=3 edges=4 violations=1 incomplete=0 invalid-policy=0 truncated=false
findings:
- violation dependency-not-allowed: the dependency is not allowed
  id: f1_23792170f929c9173c8ea2eee39ad23ba48b6b0930f35ffc8e52ba03a53ed68e
  source: internal/domain (domain)
  dependency: example.com/valado-example/internal/platform (project)
  rule: domain-is-pure
  at internal/domain/order.go:7
explanation:
  source: internal/domain components=[domain]
  rule: domain-is-pure component=domain priority=0 kind=standard allowed-targets=[same(domain)] allowed-kinds=[standard-library]
  target: internal/platform kind=project components=[platform]
  decision: denied
```

O exemplo tamén inclúe `valado-relaxed.yaml`, que permite a `domain` usar `platform`.
Compara as dúas políticas desde a mesma raíz explícita:

```sh
valado policy diff . . --base-config valado.yaml \
  --candidate-config valado-relaxed.yaml
```

```text
policy diff: pass
equivalent: false
base: 6ed555e0b142bd35759a58e2833e8ac49acc48db0cf0bee09ebb974ead34dc28
candidate: 09884a30794555bd377953edb549fa08c8ddbb91f1a7103501f929f221d758c0
summary: changes=2 truncated=false
changes:
- added allow-entry domain-is-pure/component/platform
  after: allow-entry target=component(platform)
- added allow-entry domain-is-pure/kind/project
  after: allow-entry kind=project
findings: none
```

`check` con `--config valado-relaxed.yaml` supera a comprobación con
`units=3 edges=4 violations=0`.

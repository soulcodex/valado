---
title: Manifesto da política
description: Campos, selectores, permisos, contextos, capacidades e excepcións exactos de v1alpha1.
---

Esta páxina describe a API de políticas **`v1alpha1`** que compila Valado. O esquema segue a ser a
definición normativa da estrutura dos campos: [esquema da política](/schemas/valado.schema.json).
Esta páxina explica a semántica deses campos.

## Localización do manifesto e versión fixada do esquema {#manifest-location-and-schema-pin}

Por defecto, Valado le `valado.yaml` na raíz seleccionada do repositorio. Usa
`--config` para indicar outra ruta. Unha ruta de configuración debe quedar dentro da raíz tras
resolver as ligazóns simbólicas. Unha ruta exterior considérase incompleta e non se acepta.

Para `valado init . --adapter go`, o manifesto inicial v1alpha1 usa a liña de configuración do
editor fixada á versión publicada:

<!-- x-release-please-start-version -->

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/valado/v0.1.0/schemas/valado.schema.json
apiVersion: valado.soulcodex.link/v1alpha1
analysis:
  adapter: go
components: {}
rules: []
limits:
  max_findings: 100
```

<!-- x-release-please-end -->

O esquema publicado está integrado no binario e compílase como un recurso local Draft 2020-12.
A validación durante a execución nunca consulta o URL da liña de configuración do editor.
O editor usa o URL do esquema fixado á versión publicada. A validación da CLI funciona sen conexión.

## Selección da análise {#analysis-selection}

`analysis.adapter` selecciona `go` ou `typescript`. As comprobacións usan este valor salvo que se
substitúa con `--adapter`. Se se omite, úsase Go. A inicialización rexistra o adaptador seleccionado
de forma explícita.

Isto selecciona como se analizan as dependencias, non cales están permitidas. Non cambia os permisos
arquitectónicos nin o seu `policyHash`. Para seleccionar proxectos de TypeScript, usa
[`--project`](/gl/adapters/typescript/#choose-compiler-contexts), non un array `projects` no
manifesto.

## Regras estritas de YAML {#strict-yaml-rules}

Cada lectura aplica as mesmas comprobacións antes da validación do esquema e da semántica:

- un único documento YAML
- as claves dos mapas deben ser cadeas de texto
- rexéitanse as claves de mapa duplicadas
- rexéitanse as áncoras, os alias, as claves de fusión e as etiquetas explícitas detectables
- rexéitanse as etiquetas escalares non admitidas
- o esquema rexeita as claves de obxecto descoñecidas.

As mensaxes de diagnóstico indican a ruta da configuración relativa ao repositorio e a liña e
columna lóxicas cando están dispoñibles.

## Campos de nivel superior {#top-level-fields}

| Campo          | Obrigatorio         | Estrutura                                                       |
| -------------- | ------------------- | --------------------------------------------------------------- |
| `apiVersion`   | si                  | Exactamente `valado.soulcodex.link/v1alpha1`.                   |
| `analysis`     | non, Go por defecto | Obxecto que só contén `adapter: go` ou `adapter: typescript`.   |
| `components`   | si                  | Mapa de nomes en lower-kebab a compoñentes. Pode estar baleiro. |
| `rules`        | si                  | Array de regras. Pode estar baleiro.                            |
| `capabilities` | non                 | Mapa de nomes en lower-kebab a capacidades.                     |
| `exceptions`   | non                 | Array de excepcións.                                            |
| `contexts`     | non                 | Array non baleiro de nomes en lower-kebab.                      |
| `limits`       | si                  | Obxecto con `max_findings` obrigatorio e positivo.              |

As claves descoñecidas, os ID de regra ou excepción duplicados, os nomes de compoñente duplicados
e as importacións exactas duplicadas fan que o manifesto sexa unha política non válida.

## Compoñentes {#components}

Cada compoñente ten un nome en lower-kebab e exactamente unha forma de selector.

### Compoñentes de rutas {#path-components}

```yaml
components:
  domain:
    paths:
      - internal/domain
```

Os selectores de rutas coinciden con unidades lóxicas de código fonte e destinos de dependencias do
proxecto relativos ao repositorio. Os selectores están ancorados, usan barras como separadores,
distinguen maiúsculas de minúsculas e están en UTF-8 e NFC. Admiten:

- o selector completo `.` para a raíz seleccionada do repositorio
- segmentos literais como `internal/domain`
- `*` para exactamente un segmento
- `**` para cero ou máis segmentos
- `{context}` para un segmento capturado cun nome de captura en lower-kebab.

A raíz ten cero segmentos de ruta. `**` coincide con ela, mentres que `*` e as capturas requiren
un segmento e non coinciden. `foo/**` segue a coincidir con `foo` e os seus descendentes. A raíz é
unha unidade normal de código fonte propio e un destino do proxecto, non un permiso automático.
Un compoñente `.` e un compoñente `**` solápanse na raíz: aplícanse a prioridade ordinaria das
regras de orixe e a xestión de empates, e as coincidencias de destino seguen a ser aditivas.
Non se concede prioridade aos selectores exactos, polo que unha regra ampla xa existente pode
agora clasificar a raíz.

Non son válidas as rutas absolutas, as barras invertidas, os segmentos `..`, un `.` dentro dun
selector máis longo como `./x` ou `x/.`, os patróns glob parciais, as clases de caracteres, a
negación nin as capturas duplicadas.

### Compoñentes de importación exacta {#exact-import-components}

```yaml
components:
  postgres-driver:
    imports:
      exact: github.com/jackc/pgx/v5
```

Un compoñente `imports.exact` indica un identificador de importación externa directa. Só clasifica
destinos: non pode ser a orixe dunha regra nin dunha excepción, e nunca é un destino de ruta do
código propio. Pode aparecer en `allow.components` dunha regra para clasificar esa importación
externa. As importacións exactas non teñen significado glob, de prefixo nin transitivo, e un
identificador só pode pertencer a un compoñente. Autorizar `example.com/lib` nunca autoriza
`example.com/lib/sub`.

## Regras {#rules}

Unha regra selecciona a política para as unidades de código fonte dun compoñente de rutas.

```yaml
rules:
  - id: domain-is-pure
    from: domain
    priority: 10
    kind: standard
    allow:
      components:
        - same: domain
      kinds:
        - standard-library
```

| Campo      | Obrigatorio | Significado                                                       |
| ---------- | ----------- | ----------------------------------------------------------------- |
| `id`       | si          | Identificador único de regra en lower-kebab.                      |
| `from`     | si          | Compoñente de rutas existente ao que pertence a regra.            |
| `priority` | non         | Enteiro non negativo, `0` por defecto.                            |
| `kind`     | non         | `standard`, `composition` ou `technical`. `standard` por defecto. |
| `allow`    | si          | Obxecto con `components`, `capabilities` e `kinds` opcionais.     |

### Selección da orixe {#source-selection}

Unha unidade de código fonte pode coincidir con varios compoñentes de rutas. Valado selecciona a
única regra coa prioridade máis alta entre eses compoñentes. Un empate entre regras de prioridade
máxima non se resolve por suposición: é un achado `invalid-policy`.

Unha unidade de código fonte sen regra seleccionada produce `unclassified-first-party-unit`.
`valado check` comunícao como un incumprimento. `valado config check` comunícao como
`invalid-policy`. Configura unha regra para cada compoñente que conteña código fonte.

### Destinos permitidos {#allow-targets}

`allow.components` acepta:

- un nome de compoñente, que coincide co destino declarado dese compoñente
- `{same: name}`, que debe indicar o propio compoñente de orixe da regra
- `"*"`, só nunha regra `composition` ou `technical`. Expándese unicamente aos compoñentes de
  rutas declarados, nunca aos compoñentes `imports.exact`.

As entradas de permiso son aditivas. Unha aresta está permitida cando o seu destino coincide con
polo menos unha entrada de permiso e o filtro de tipos permite o seu tipo de dependencia.

### Tipos de dependencia {#dependency-kinds}

`allow.kinds` filtra as arestas `project`, `external` e `standard-library`:

- unha dependencia do proxecto debe resolverse a unha unidade lóxica de destino que coincida cun
  compoñente de rutas declarado
- unha dependencia externa só se clasifica mediante un compoñente `imports.exact` coincidente
- as importacións da biblioteca estándar non necesitan un compoñente, pero só están permitidas
  cando `standard-library` aparece en `kinds`.

Cando `kinds` se omite ou está baleiro, as dependencias do proxecto e externas non se filtran por
tipo. As importacións da biblioteca estándar seguen sen estar permitidas. Engade
`standard-library` de forma explícita cando unha regra deba permitilas.

Un destino do proxecto sen compoñente declarado produce `unclassified-first-party-target`: un
incumprimento en `check` e `invalid-policy` en `config check`. En `check`, unha importación externa
sen compoñente exacto coincidente denégase, non se considera sen clasificar.

### Tipos de regra {#rule-kinds}

As regras `standard` describen permisos ordinarios. As regras `composition` e `technical` serven
para facer explícito o destino `"*"` que abrangue todo o código propio. Unha regra estándar que
usa `"*"` é unha política non válida.

## Contextos {#contexts}

Un segmento `{context}` captura o valor observado no selector coincidente do compoñente de orixe
gañador.

```yaml
components:
  accounts:
    paths:
      - internal/accounts/{context}/domain
contexts:
  - accounts
  - billing
```

A clave `contexts` ten dous estados:

- ausente: modo de inferencia. Os valores observados comunícanse e nunca se consideran non
  declarados
- presente: unha lista de declaracións non baleira é a referencia normativa e compárase de forma
  exacta, distinguindo tamén maiúsculas de minúsculas.

No modo declarado, un valor observado que non figure na lista de declaracións produce
`undeclared-context`: un incumprimento en `check` e `invalid-policy` en `config check`. Un valor
declarado que non se observa está inactivo e é válido. Os contextos declarados requiren polo menos
un selector de rutas cunha captura `{context}`. Cada valor de contexto debe ser un único segmento
de ruta seguro. O adaptador conserva as maiúsculas, as minúsculas e o valor observados.

## Capacidades {#capabilities}

Unha capacidade concede a unha regra o uso directo dun subconxunto documentado da API de Go dun
compoñente de destino. É un permiso máis restrinxido que permitir o paquete.

```yaml
components:
  domain:
    paths:
      - internal/domain
  utilities:
    paths:
      - internal/utilities
capabilities:
  domain-utility-functions:
    target: utilities
    go:
      package: example.com/service/internal/utilities
      functions:
        - IsAlphaNumeric
        - MillisToTime
    reason: Required deterministic value transformations in domain code.
    owner: platform-team
    reference: ARCH-123
rules:
  - id: domain-is-pure
    from: domain
    allow:
      components:
        - same: domain
      capabilities:
        - domain-utility-functions
      kinds:
        - standard-library
```

Unha capacidade require:

- un compoñente de destino existente
- a ruta canónica exacta de importación de exactamente un paquete seleccionado dese compoñente
  no contexto de compilación seleccionado
- un ou máis nomes exactos de funcións exportadas definidas a nivel de paquete
- texto non baleiro en `reason`, `owner` e `reference`.

Non se admiten tipos, métodos, variables nin constantes. Non se permiten comodíns. Unha regra que
indique unha capacidade non debe permitir tamén de forma xeral o compoñente de destino da
capacidade, nin sequera mediante `"*"`. Esa superposición constitúe unha política non válida.

Nunha aresta cuxa dependencia é o paquete da capacidade, o veredicto determínase polos usos directos
rexistrados, non polo permiso ordinario do compoñente:

- requírese polo menos unha referencia directa a unha función declarada
- cada referencia rexistrada desde esa unidade de código fonte ao paquete debe corresponder a
  unha función declarada definida a nivel de paquete
- unha importación en branco, unha función non declarada ou un membro que non sexa unha función
  fan que se denegue a aresta
- unha excepción non substitúe unha decisión de capacidade.

`config check` verifica a identidade do paquete, a pertenza ao destino e a existencia dos membros.
Unha discrepancia confirmada é `invalid-policy`. A información sobre código fonte ou tipos que
non se poida resolver segue a ser `incomplete`. O adaptador de Go declara resolución de capacidades
en v1. Unha capacidade concede o uso directo por parte de quen chama. Non afirma nada sobre o
peche de dependencias nin a implementación do propio paquete de destino.

## Excepcións {#exceptions}

Unha excepción é unha desviación temporal e exacta para unha dependencia directa.

```yaml
exceptions:
  - id: legacy-import
    source: infrastructure
    dependency: example.com/legacy/client
    reason: Migration in progress.
    owner: platform-team
    reference: ARCH-456
    expires_on: 2026-12-31
```

Todos os campos son obrigatorios. `expires_on` é unha data do calendario en UTC. A excepción está
activa ata esa data incluída e pasa a ser unha política non válida ás `00:00:00Z` do día seguinte.
As excepcións son exactas: non admiten comodíns, grupos nin significado transitivo. Unha excepción
pode permitir unha aresta ordinaria que doutro xeito se denegaría. Non se aplica a unha aresta
rexida por unha capacidade.

## Límites e hash da política {#limits-and-policy-hash}

`limits.max_findings` é obrigatorio, positivo e non pode superar `1000000`. Limita os achados
conservados e as listas de contextos e unidades do informe. Os recontos de `summary` seguen a ser
exactos, e `summary.truncated` é `true` cando algunha lista limitada omite entradas.

`policyHash` é un SHA-256 da proxección semántica canónica da política. Os comentarios, a orde das
claves YAML, as formas equivalentes de usar comiñas, as localizacións no código fonte e omitir ou
indicar de forma explícita o tipo `standard` non o cambian. O tipo de regra, os destinos, os
motivos, os responsables, as referencias, a caducidade, os contextos, os tipos permitidos, as
capacidades, as excepcións e o límite de achados si o cambian.

## Alcance do adaptador de Go {#go-adapter-scope}

Os adaptadores de linguaxe achegan información ao núcleo de políticas independente da linguaxe.
O adaptador de Go usa este contrato de análise:

- analiza as importacións directas dos paquetes seleccionados no contexto de compilación de
  `go.mod` ou `go.work` da raíz, incluídas as variantes de proba
- un paquete de Go na raíz seleccionada do repositorio é a unidade lóxica e o destino do proxecto
  `.`, mentres que os seus ficheiros conservan localizacións ordinarias como `root.go`
- só resolve substitucións locais e espazos de traballo cando permanecen dentro da raíz do
  repositorio
- execútase con `GOPROXY=off`, `GOSUMDB=off`, `GOENV=off`, `GOFLAGS` baleiro e
  `GOTOOLCHAIN=local`. Debe haber unha cadea de ferramentas de Go dispoñible localmente
- non analiza dependencias transitivas
- as importacións de cgo comunícanse como incompletas
- un repositorio non baleiro sen `go.mod` nin `go.work` na raíz devolve `root-module-missing` como
  incompleto, incluídos os repositorios cuxo código fonte non é Go
- a única excepción para repositorios baleiros só acepta directorios baleiros, o ficheiro de
  política seleccionado e os metadatos de Git da raíz (directorio `.git` ou ficheiro gitfile).
  As ligazóns simbólicas ou calquera outra entrada fan que se rexeite.

Un resultado satisfactorio significa que o contexto de compilación de Go seleccionado cumpre a
política declarada. Non afirma que se analizase código fonte de linguaxes non admitidas.

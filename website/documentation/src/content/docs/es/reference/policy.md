---
title: Manifiesto
description: 'Referencia de la API v1alpha1: campos, selectores, permisos, contextos, capacidades y excepciones.'
---

Esta página describe la API de políticas **`v1alpha1`** que compila Valado. El
[esquema JSON](/schemas/valado.schema.json) define los campos y la estructura que debe cumplir el
manifiesto. Aquí se explica el comportamiento de sus campos. El esquema servido y el binario
utilizan el mismo archivo fuente.

La política inicial es un manifiesto completo. Los demás ejemplos YAML de esta página son fragmentos
que debes incorporar a tu manifiesto.

## Ubicación y esquema {#manifest-location-and-schema-pin}

Valado lee `valado.yaml` en la raíz seleccionada. `--config` permite otra ruta contenida en esa raíz
tras resolver enlaces simbólicos. Una ruta exterior produce `incomplete`.

Con `valado init .`, la política inicial genérica utiliza el modeline fijado a la versión:

<!-- x-release-please-start-version -->

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/valado/v0.3.3/schemas/valado.schema.json
apiVersion: valado.soulcodex.link/v1alpha1
components: {}
rules: []
limits:
  max_findings: 100
```

<!-- x-release-please-end -->

El binario incluye el esquema Draft 2020-12 y lo valida localmente. Nunca descarga la URL de la
primera línea. Esa URL permite al editor consultar el esquema de la versión indicada.

## Selección de análisis {#analysis-selection}

Selecciona el adaptador en cada comando de análisis con `--adapter go` o `--adapter typescript`.
Si omites la opción, se usa Go. La selección pertenece al comando, no al manifiesto.

Esta selección determina cómo se analizan las dependencias, no cuáles están permitidas. No cambia
los permisos arquitectónicos ni su `policyHash`. Para seleccionar proyectos de TypeScript, usa
[`--project`](/es/adapters/typescript/#choose-compiler-contexts), no un array `projects` en el
manifiesto.

## YAML estricto {#strict-yaml-rules}

Antes del esquema y la validación semántica se exige:

- Un único documento YAML.
- Las claves de los mapas deben ser cadenas y no pueden repetirse.
- Sin anclas, alias, claves de fusión ni etiquetas explícitas detectables.
- Sin etiquetas escalares no admitidas.
- Sin claves desconocidas en objetos del esquema.

Los diagnósticos muestran la ruta relativa de la política y la línea/columna lógica cuando están
disponibles.

## Campos principales {#top-level-fields}

| Campo          | Obligatorio | Forma                                                         |
| -------------- | ----------- | ------------------------------------------------------------- |
| `apiVersion`   | Sí          | Exactamente `valado.soulcodex.link/v1alpha1`.                 |
| `components`   | Sí          | Mapa de nombres lower-kebab a componentes. Puede estar vacío. |
| `rules`        | Sí          | Array de reglas. Puede estar vacío.                           |
| `capabilities` | No          | Mapa lower-kebab de capacidades.                              |
| `exceptions`   | No          | Array de excepciones.                                         |
| `contexts`     | No          | Array no vacío de nombres lower-kebab.                        |
| `limits`       | Sí          | Objeto con `max_findings` positivo y obligatorio.             |

Claves desconocidas, IDs de regla/excepción duplicados, nombres de componente duplicados e
importaciones exactas duplicadas invalidan la política.

## Componentes {#components}

Un componente tiene un nombre en minúsculas separado por guiones (`lower-kebab`) y una única forma
de selector.

### Componentes de rutas {#path-components}

```yaml
components:
  domain:
    paths:
      - internal/domain
```

Seleccionan unidades lógicas relativas al repositorio y destinos propios. Los selectores están
anclados, usan `/`, distinguen mayúsculas y minúsculas y requieren UTF-8 NFC.

| Selector          | Coincidencia                                  |
| ----------------- | --------------------------------------------- |
| `.`               | Solo la raíz seleccionada.                    |
| `internal/domain` | Segmentos literales.                          |
| `*`               | Exactamente un segmento.                      |
| `**`              | Cero o más segmentos.                         |
| `{context}`       | Un segmento capturado con nombre lower-kebab. |

La raíz tiene cero segmentos. `**` la incluye. `*` y las capturas no. `foo/**` incluye `foo` y sus
descendientes.

La raíz es una unidad y un destino propio normal, no un permiso automático. `.` y `**` se solapan en
ella. Se aplica la única regla que corresponda a esa unidad. Si hay varias reglas aplicables, la
selección es ambigua y produce `ambiguous-source-rule` con resultado `invalid-policy`. Para los
destinos basta con que coincida alguno de los selectores permitidos. Un selector exacto no desplaza
a uno más amplio.

Son inválidos las rutas absolutas, barras invertidas, segmentos `..`, `.` dentro de un selector
mayor (`./x`, `x/.`), globs parciales, clases de caracteres, negación y capturas duplicadas.

### Importaciones exactas {#exact-import-components}

```yaml
components:
  postgres-driver:
    imports:
      exact: github.com/jackc/pgx/v5
```

Clasifican un identificador de importación externa directa. Solo son destinos: no pueden originar
reglas o excepciones ni representan destinos propios de rutas. Pueden figurar en `allow.components`.

No tienen semántica de glob, prefijo o transitividad. Cada identificador pertenece como máximo a un
componente. Permitir `example.com/lib` no permite `example.com/lib/sub`.

## Reglas {#rules}

Una regla define los permisos de dependencia de las unidades de un componente de rutas:

```yaml
rules:
  - id: domain-is-pure
    from: domain
    kind: standard
    allow:
      components:
        - same: domain
      kinds:
        - standard-library
```

| Campo   | Obligatorio | Significado                                                          |
| ------- | ----------- | -------------------------------------------------------------------- |
| `id`    | Sí          | ID lower-kebab único.                                                |
| `from`  | Sí          | Componente de rutas existente.                                       |
| `kind`  | No          | `standard`, `composition` o `technical`. Predeterminado: `standard`. |
| `allow` | Sí          | Objeto con `components`, `capabilities` y `kinds` opcionales.        |

### Selección del origen {#source-selection}

Valado selecciona la única regla aplicable a la unidad de origen. Si se aplican varias reglas, la
selección es ambigua y produce `ambiguous-source-rule` con resultado `invalid-policy`. Coincidir con
varios componentes no es ambiguo por sí solo. La especificidad de los selectores no resuelve la
selección.

Una unidad sin regla seleccionada produce `unclassified-first-party-unit`: `violation` en `check` e
`invalid-policy` en `config check`. Declara una regla para cada componente con código.

### Destinos permitidos {#allow-targets}

`allow.components` admite:

- El nombre de un componente, para sus destinos declarados.
- `{same: name}`, solo si nombra al componente origen de esa regla.
- `"*"`, solo en reglas `composition` o `technical`. Se expande a componentes de rutas declarados,
  nunca a importaciones exactas.

Los permisos de destino se suman. La dependencia debe coincidir con un destino permitido y su tipo
debe estar admitido por el filtro `kinds`. `allow: {}` es válido y no
concede permisos ordinarios.

### Tipos de dependencia {#dependency-kinds}

`allow.kinds` filtra `project`, `external` y `standard-library`:

- Un destino `project` debe coincidir con un componente de rutas declarado.
- Una dependencia `external` solo se clasifica mediante `imports.exact`.
- La biblioteca estándar no necesita componente, pero exige `standard-library` en `kinds`.

Si `kinds` falta o está vacío, no filtra por tipo las dependencias propias/externas. La biblioteca
estándar sigue sin estar permitida.

Un destino propio sin componente produce `unclassified-first-party-target`: `violation` en `check` e
`invalid-policy` en `config check`. Una importación externa sin componente exacto se deniega en
`check`, no se trata como destino propio sin clasificar.

### Tipos de regla {#rule-kinds}

`standard` expresa permisos ordinarios. `composition` y `technical` hacen explícito el uso de `"*"`
para todos los destinos propios declarados. Una regla `standard` con `"*"` es inválida.

## Contextos {#contexts}

`{context}` captura un valor observado en el selector coincidente del componente de origen cuya
regla se ha seleccionado:

```yaml
components:
  accounts:
    paths:
      - internal/accounts/{context}/domain
contexts:
  - accounts
  - billing
```

- Sin `contexts`, el modo es inferido. Informa de valores observados sin tratarlos como no
  declarados.
- Con `contexts`, la lista no vacía define los valores admitidos y se compara exactamente, incluidas
  mayúsculas y minúsculas.

En el modo declarado, un valor observado que no figura en la lista produce `undeclared-context`:
`violation` en `check` e `invalid-policy` en `config check`. Un contexto declarado no observado está
inactivo y es válido.

Declarar contextos exige al menos un selector con captura `{context}`. Los valores deben ser
segmentos de ruta seguros. El adaptador conserva el valor y sus mayúsculas/minúsculas.

## Capacidades {#capabilities}

Una capacidad concede el uso directo de un subconjunto de la API de Go de un componente destino.
Permite funciones exportadas a nivel de paquete:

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

Requiere componente destino existente, importación canónica exacta de un único paquete seleccionado
de ese componente, al menos una función exportada exacta y textos no vacíos en `reason`, `owner` y
`reference`.

No admite tipos, métodos, variables, constantes ni comodines. La regla no puede permitir también el
componente destino de forma amplia, tampoco mediante `"*"`. Ese solapamiento invalida la política.

Cuando una dependencia apunta al paquete de la capacidad, deciden los usos directos registrados:

- Debe existir al menos una referencia directa a una función declarada.
- Toda referencia registrada de esa unidad al paquete debe ser una función declarada a nivel de
  paquete.
- Una importación por efectos secundarios (`_`), una función no declarada o un miembro que no sea
  una función hacen que se deniegue la dependencia.
- Una excepción no permite saltarse las restricciones de la capacidad.

`config check` verifica identidad del paquete, pertenencia al destino y existencia de miembros. Una
incompatibilidad confirmada produce `invalid-policy`. La evidencia de código o tipos sin resolver
produce `incomplete`.

Un adaptador sin resolución de capacidades acepta un manifiesto compartido solo si ninguna regla
aplicable a sus unidades de código observadas hace referencia a capacidades. Si una regla hace
referencia a una capacidad y se aplica a una unidad de código observada por el adaptador, Valado
devuelve `invalid-policy` con `adapter-capability-unavailable`, aunque no exista una dependencia
coincidente. Las declaraciones inactivas quedan sin verificar por ese adaptador.

El permiso cubre el uso directo por parte del código que llama a la función. No concede permisos
sobre la implementación ni las dependencias transitivas del paquete destino.

## Excepciones {#exceptions}

Una excepción permite temporalmente una dependencia directa identificada de forma exacta:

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

Todos los campos son obligatorios. `expires_on` es una fecha UTC. La excepción permanece activa
hasta esa fecha, inclusive. A las `00:00:00Z` del día siguiente invalida la política.

No admite comodines, grupos ni transitividad. Puede permitir una dependencia ordinaria denegada,
pero no permite saltarse una restricción de capacidad.

## Límites y hash {#limits-and-policy-hash}

`limits.max_findings` es obligatorio, positivo y como máximo `1000000`. Limita los hallazgos
incluidos en el resultado y las listas de unidades y contextos del informe. Los recuentos de
`summary` siguen siendo exactos. `summary.truncated` indica que alguna lista omite entradas.

`policyHash` es el SHA-256 de la proyección semántica canónica. No cambia por comentarios, orden de
claves, comillas equivalentes, ubicaciones o por omitir/escribir `standard`. Sí cambia por tipos de
regla, destinos, motivos, responsables, referencias, caducidad, contextos, tipos permitidos,
capacidades, excepciones y límite de hallazgos.

## Alcance del adaptador {#go-adapter-scope}

Los adaptadores aportan evidencia al núcleo de políticas independiente del lenguaje. Consulta el
[contrato de análisis de Go](/es/adapters/go/) para conocer sus unidades, contexto de compilación y
límites. Un resultado `pass` se aplica a la evidencia analizada, no a código ajeno a ese alcance.

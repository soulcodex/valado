---
title: Adaptador de TypeScript
description: Comproba os límites arquitectónicos en TypeScript, TSX e scripts integrados de Vue, escolle os proxectos tsconfig e coñece os límites da análise.
sidebar:
  label: Compatibilidade con TypeScript
---

## Selecciona o adaptador {#select-the-adapter}

[Instala a compatibilidade con TypeScript](/gl/guides/installation/) e executa:

```sh kind="commands"
valado init .
# Declare components and rules in valado.yaml.
valado config check . --adapter typescript
valado check . --adapter typescript
```

Indica `--adapter typescript` en cada comando de análise. A selección do adaptador non se garda na
política.

## Prepara o teu proxecto {#prepare-source-inputs}

Proporciona os ficheiros de código fonte, os ficheiros tsconfig e os paquetes e tipos locais
necesarios para resolver as importacións. Valado comproba as importacións directas e as
reexportacións, incluídas as importacións só de tipos e as que non se usan. Resolve os alias antes
de comprobar o destino segundo a túa política arquitectónica.

Cada ficheiro de código fonte TypeScript, TSX ou compoñente de ficheiro único de Vue é unha
unidade de código fonte para a política. As rutas dos compoñentes seleccionan ficheiros relativos
á raíz seleccionada. As localizacións dos achados identifican ese ficheiro e a liña da
importación. Nos ficheiros Vue, Valado comproba as importacións dos bloques integrados `<script>`
e `<script setup>` escritos no ficheiro e segue as importacións literais ata os destinos do
proxecto. Os conceptos de política son os mesmos que en Go, onde as unidades son paquetes.
O directorio do ficheiro de política non cambia estas rutas.

## Escolle os proxectos tsconfig {#choose-compiler-contexts}

Por defecto, Valado usa `tsconfig.json` da raíz seleccionada e as súas referencias a proxectos
admitidas. Para seleccionar outros proxectos, repite `--project`. Nun repositorio independente que
teña realmente `frontend/tsconfig.json` e `backend/tsconfig.json`, selecciona explicitamente a
unión dos dous:

```sh kind="commands"
valado config check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
valado check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
```

As rutas son relativas á raíz seleccionada. Os proxectos explícitos substitúen a selección por
defecto. Se non hai un tsconfig na raíz, selecciona un proxecto de forma explícita. Valado non
adiviña a localización de proxectos aniñados. O
[exemplo de TypeScript](/gl/guides/project-boundaries/) ten, en cambio, un único tsconfig Bundler na
raíz que abrangue os ficheiros de frontend, backend e compartidos.

As configuracións Bundler e NodeNext poden resolver a mesma importación de xeito diferente.
Escolle os proxectos que usa o teu código. Seleccionar proxectos non autoriza importacións entre
eles. A túa política controla os permisos.

## Categorías de dependencias {#dependency-evidence}

Valado distingue entre dependencias do proxecto, externas e da biblioteca estándar. Un alias que
apunta ao teu propio código fonte segue sendo unha dependencia do proxecto e debe estar permitido
pola política. Cada aresta directa avalíase segundo a regra de orixe seleccionada, incluídas as
importacións usadas só para tipos. As dependencias externas usan a identidade do paquete, de modo
que unha subruta resolta comparte a autorización do seu paquete en lugar de autorizarse por
separado. Só se analizan as importacións directas, non as dependencias transitivas.

[Guard e os hooks xestionados](/gl/guides/workflow/) usan a mesma unión de proxectos seleccionada e
o contexto compatible do adaptador instalado. Guard de TypeScript rexeita as opcións exclusivas de
Go, como `--go-version` ou `--cgo`. Cada invocación selecciona un adaptador. Varias políticas non
combinan Go e TypeScript nun único grafo entre linguaxes.

## Límites da análise {#analysis-limits}

- As importacións sen resolver poden facer que a análise sexa incompleta. Os destinos calculados
  quedan fóra de cobertura: non engaden ningunha aresta e por si sós non fan que unha comprobación
  sexa incompleta, e non se consideran nin aprobados nin denegados. As importacións e literais
  admitidos requiridos que non se resolvan, escapen da raíz ou usen unha forma non admitida impiden
  un resultado `pass`.
- Un resultado `pass` abrangue as fontes e formas estáticas admitidas que se analizan, non todos os
  ficheiros que un comodín poida seleccionar, todas as configuracións de compilación nin os grafos
  xerados ou de execución. Os ficheiros Svelte non admitidos que só selecciona un comodín non
  constitúen cobertura de Svelte.
- A compatibilidade con Vue abrangue as importacións dos bloques integrados `<script>` e
  `<script setup>` escritos no ficheiro, incluídos os ficheiros con ambos os scripts e as
  importacións literais de destinos do proxecto. As expresións de modelo, os estilos, os bloques
  personalizados, o preprocesado, as importacións automáticas e as importacións xeradas polo
  compilador quedan fóra deste perfil. Cada script analízase por separado en lugar de modelar as
  vinculacións completas de Vue; as referencias a cargadores que dependen de declaracións doutro
  bloque infórmanse como non admitidas. Os compoñentes de ficheiro único de Svelte non son
  compatibles.
- As linguaxes de script ou atributos non admitidos de Vue, o atributo externo `src` e os bloques
  mal formados ou duplicados producen un resultado non satisfactorio en lugar de omitirse.
- TypeScript non resolve capacidades. Un manifesto compartido pode declarar capacidades de Go que
  ningunha regra aplicable a unidades de código fonte de TypeScript observadas mencione, como as
  usadas só por regras de código Go. A validación do manifesto completo e o seu `policyHash` seguen
  aplicándose, e as comprobacións de Go aplican as capacidades de Go. Calquera regra que se aplique
  a unidades de código fonte observadas admitidas polo adaptador de TypeScript, incluídos os
  ficheiros Vue, e mencione unha capacidade é `invalid-policy` con
  `adapter-capability-unavailable`.
- Un adaptador ausente ou incompatible detén a comprobación. Instala ou actualiza a compatibilidade
  con TypeScript antes de tentalo de novo.

Unha comprobación satisfactoria da configuración demostra a validez e a aplicabilidade da
política, non o cumprimento das dependencias. Executa `check` para avaliar as arestas.

Segue os [límites entre frontend e backend](/gl/guides/project-boundaries/) ou os
[límites da UI compartida en React](/gl/guides/react-boundaries/) para ver exemplos concretos.

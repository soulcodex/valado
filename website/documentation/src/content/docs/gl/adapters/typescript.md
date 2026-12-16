---
title: Adaptador de TypeScript
description: Comproba os límites arquitectónicos en TypeScript e TSX, escolle os proxectos tsconfig e coñece os límites da análise.
sidebar:
  label: Adaptador de TypeScript
---

## Selecciona o adaptador {#select-the-adapter}

[Instala a compatibilidade con TypeScript](/gl/guides/installation/) e inicializa a política:

```sh
valado init .
# Define os compoñentes e as regras en valado.yaml.
valado config check . --adapter typescript
valado check . --adapter typescript
```

Selecciona TypeScript con `--adapter typescript` en cada comando de análise.

## Prepara o teu proxecto {#prepare-source-inputs}

Proporciona os ficheiros de código fonte, os ficheiros tsconfig e os paquetes e tipos locais
necesarios para resolver as importacións. Valado comproba as importacións directas e as
reexportacións, incluídas as importacións só de tipos e as que non se usan. Resolve os alias antes
de comprobar o destino segundo a túa política arquitectónica.

Cada ficheiro de código fonte TypeScript ou TSX é unha unidade de código fonte para a política.
As rutas dos compoñentes corresponden a ficheiros.

## Escolle os proxectos tsconfig {#choose-compiler-contexts}

Por defecto, Valado usa `tsconfig.json` da raíz seleccionada e as súas referencias a proxectos
admitidas. Para seleccionar outros proxectos, repite `--project`:

```sh
valado config check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
valado check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
```

As rutas son relativas á raíz seleccionada. Os proxectos explícitos substitúen a selección por
defecto. Se non hai un tsconfig na raíz, selecciona un proxecto de forma explícita.

As configuracións Bundler e NodeNext poden resolver a mesma importación de xeito diferente.
Escolle os proxectos que usa o teu código. Seleccionar proxectos non autoriza importacións entre
eles. A túa política controla os permisos.

## Categorías de dependencias {#dependency-evidence}

Valado distingue entre dependencias do proxecto, externas e da biblioteca estándar. Un alias que
apunta ao teu propio código fonte segue sendo unha dependencia do proxecto e debe estar permitido
pola política.

## Límites da análise {#analysis-limits}

- As importacións sen resolver ou calculadas poden facer que a análise sexa incompleta. Non se
  consideran permitidas.
- Un resultado satisfactorio abrangue os proxectos seleccionados, non todas as configuracións de
  compilación nin todos os ficheiros xerados.
- A compatibilidade con TypeScript e TSX non inclúe os compoñentes de ficheiro único de Vue ou
  Svelte.
- Os campos de capacidade específicos de Go non se aplican a TypeScript.
- Un adaptador ausente ou incompatible detén a comprobación. Instala ou actualiza a compatibilidade
  con TypeScript antes de tentalo de novo.

Consulta os [límites entre frontend e backend](/gl/guides/project-boundaries/) ou os
[límites da interface compartida en React](/gl/guides/react-boundaries/) para ver exemplos
concretos.

---
title: Adaptador de TypeScript
description: Comprueba límites arquitectónicos en TypeScript y TSX, selecciona proyectos tsconfig y conoce los límites del análisis.
sidebar:
  label: Soporte de TypeScript
---

## Selecciona el adaptador {#select-the-adapter}

[Instala el soporte de TypeScript](/es/guides/installation/) y ejecuta:

```sh
valado init .
# Define los componentes y las reglas en valado.yaml.
valado config check . --adapter typescript
valado check . --adapter typescript
```

Edita la política inicial y selecciona `--adapter typescript` en cada comando de análisis.
El adaptador no se guarda en la política.

## Prepara tu proyecto {#prepare-source-inputs}

Proporciona el código, los archivos tsconfig y los paquetes y tipos locales necesarios para resolver
las importaciones. Valado comprueba importaciones directas y reexportaciones, incluidas las de tipos
y las que no se utilizan. Resuelve los alias antes de comprobar el destino según tu política.

Cada archivo TypeScript o TSX es una unidad de código de la política. Las rutas de los componentes
seleccionan archivos.

## Elige los proyectos tsconfig {#choose-compiler-contexts}

Valado utiliza de forma predeterminada el `tsconfig.json` de la raíz seleccionada y sus referencias
de proyecto admitidas. Para elegir otros proyectos, repite `--project`:

```sh
valado config check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
valado check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
```

Las rutas parten de la raíz seleccionada. Los proyectos explícitos sustituyen la selección
predeterminada. Si no hay un tsconfig en la raíz, selecciona un proyecto.

Bundler y NodeNext pueden resolver una misma importación de forma distinta. Elige los proyectos que
utiliza tu código. Seleccionarlos no concede permisos entre ellos. Los permisos los define tu
política.

## Categorías de dependencias {#dependency-evidence}

Valado distingue dependencias del proyecto, externas y de la biblioteca estándar. Un alias que
apunta a tu código sigue siendo una dependencia del proyecto y necesita permiso en la política.

## Límites del análisis {#analysis-limits}

- Las importaciones sin resolver o calculadas pueden dejar el análisis incompleto. No se consideran
  permitidas.
- Un resultado `pass` cubre los proyectos seleccionados, no todas las configuraciones ni los
  archivos generados.
- El soporte de TypeScript y TSX no incluye componentes de archivo único de Vue o Svelte.
- Los campos de capacidades específicos de Go no se aplican a TypeScript.
- Si el adaptador falta o es incompatible, la comprobación se detiene. Instala o actualiza el
  soporte de TypeScript antes de repetirla.

Sigue los ejemplos de [límites entre frontend y backend](/es/guides/project-boundaries/) o de
[UI compartida en React](/es/guides/react-boundaries/).

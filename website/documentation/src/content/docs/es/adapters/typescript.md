---
title: Adaptador de TypeScript
description: Comprueba límites arquitectónicos en TypeScript, TSX y scripts integrados de Vue, selecciona proyectos tsconfig y conoce los límites del análisis.
sidebar:
  label: Soporte de TypeScript
---

## Selecciona el adaptador {#select-the-adapter}

[Instala el soporte de TypeScript](/es/guides/installation/) y ejecuta:

```sh kind="commands"
valado init .
# Declare components and rules in valado.yaml.
valado config check . --adapter typescript
valado check . --adapter typescript
```

Usa `--adapter typescript` en cada comando de análisis. La selección de adaptador no se guarda en la
política.

## Prepara tu proyecto {#prepare-source-inputs}

Proporciona el código, los archivos tsconfig y los paquetes y tipos locales necesarios para resolver
las importaciones. Valado comprueba importaciones directas y reexportaciones, incluidas las de tipos
y las que no se utilizan. Resuelve los alias antes de comprobar el destino según tu política
arquitectónica.

Cada archivo TypeScript, TSX o `.vue` constituye una unidad de código de la política. Las rutas
de componentes seleccionan archivos relativos a la raíz elegida.
Las ubicaciones de hallazgos indican ese archivo y la línea de importación. En los archivos Vue,
Valado comprueba las importaciones de los bloques integrados `<script>` y `<script setup>` escritos
en el archivo y sigue las importaciones literales hasta los destinos del proyecto. Los conceptos
de política son los mismos que en Go, donde las unidades son paquetes. El directorio del archivo
de política no cambia estas rutas.

## Elige los proyectos tsconfig {#choose-compiler-contexts}

Valado usa por defecto el `tsconfig.json` de la raíz seleccionada y sus referencias de proyecto
admitidas. Para elegir otros proyectos, repite `--project`. En otro repositorio que realmente tenga
`frontend/tsconfig.json` y `backend/tsconfig.json`, selecciona explícitamente su unión:

```sh kind="commands"
valado config check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
valado check . --project frontend/tsconfig.json --project backend/tsconfig.json --adapter typescript
```

Las rutas son relativas a la raíz seleccionada. Los proyectos explícitos sustituyen la selección
predeterminada. Si no hay un tsconfig raíz, selecciona un proyecto explícitamente. Valado no adivina
la ubicación de proyectos anidados. El
[ejemplo básico de TypeScript](/es/guides/project-boundaries/) tiene un único tsconfig Bundler raíz
que incluye los archivos de frontend, backend y shared.

Las configuraciones Bundler y NodeNext pueden resolver una misma importación de forma distinta.
Elige los proyectos que utiliza tu código. Seleccionarlos no concede permisos de importación entre
ellos. Tu política define los permisos.

## Categorías de dependencias {#dependency-evidence}

Valado distingue dependencias del proyecto, externas y de la biblioteca estándar. Un alias que
apunta a tu código sigue siendo una dependencia del proyecto y necesita permiso en la política. Cada
dependencia directa se evalúa según la regla de origen seleccionada, incluidas las importaciones
solo de tipos. Las dependencias externas se identifican por paquete, de modo que una subruta
resuelta comparte la autorización de su paquete en lugar de autorizarse por separado. Solo se
analizan las importaciones directas, no las dependencias transitivas.

[Guard y los hooks gestionados](/es/guides/workflow/) usan la misma unión de proyectos seleccionados
y el contexto del adaptador compatible instalado. Guard con TypeScript rechaza opciones exclusivas
de Go como `--go-version` o `--cgo`. Cada ejecución selecciona un adaptador. Varias políticas no
combinan Go y TypeScript en un grafo conjunto entre lenguajes.

## Límites del análisis {#analysis-limits}

- Las importaciones sin resolver pueden dejar el análisis incompleto. Los destinos calculados
  quedan fuera de la cobertura. No añaden dependencias al grafo y, por sí solos, no hacen que la
  comprobación sea incompleta. Valado no los considera permitidos ni denegados. Las importaciones
  con un destino literal que Valado deba analizar impiden un resultado `pass` si no se pueden
  resolver, quedan fuera de la raíz o usan una forma no admitida.
- Un resultado `pass` cubre las fuentes y formas estáticas admitidas que se analizan, no todos los
  archivos que un comodín pueda seleccionar, todas las configuraciones de compilación ni los grafos
  generados o de ejecución. Los archivos Svelte no admitidos que se seleccionan únicamente mediante
  un selector con comodines no se analizan ni cuentan como cobertura de Svelte.
- La compatibilidad con Vue cubre las importaciones de los bloques integrados `<script>` y
  `<script setup>` escritos en el archivo, incluidos los archivos con ambos scripts y las
  importaciones literales de destinos del proyecto. Las expresiones de plantilla, los estilos, los
  bloques personalizados, el preprocesado, las autoimportaciones y las importaciones generadas por
  el compilador quedan fuera de este perfil. Cada script se analiza por separado, sin modelar todas
  las vinculaciones de Vue. Las referencias a cargadores que dependen de
  declaraciones de otro bloque se notifican como no admitidas. Los componentes de archivo único de
  Svelte no son compatibles.
- Los lenguajes o atributos de script no admitidos, los scripts que usan `src` para cargar código
  de otro archivo y los bloques mal formados o duplicados impiden un resultado `pass`. Valado no
  omite estos casos.
- El adaptador de TypeScript no resuelve capacidades. Un manifiesto compartido puede declarar
  capacidades de Go que ninguna regla aplicable a las unidades de código observadas por este
  adaptador utilice. La validación de todo el manifiesto y su `policyHash` siguen aplicándose.
  Las comprobaciones de Go siguen aplicando las capacidades de Go. Si una regla hace referencia a
  una capacidad y se aplica a una unidad de código observada y admitida por este adaptador, Valado
  devuelve `invalid-policy` con `adapter-capability-unavailable`. Esto incluye los archivos Vue.
- Si el adaptador falta o es incompatible, la comprobación se detiene. Instala o actualiza el
  soporte de TypeScript antes de repetirla.

Un `pass` en la validación de configuración confirma que la política es válida y aplicable, no que
las dependencias la cumplan. Ejecuta `check` para evaluar las dependencias.

Consulta los ejemplos de [límites entre frontend y backend](/es/guides/project-boundaries/) o de
[límites de UI compartida en React](/es/guides/react-boundaries/).

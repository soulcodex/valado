---
title: Una intención, límites claros
description: Entiende el núcleo de políticas, la función de los adaptadores y la separación entre intención arquitectónica y lenguaje.
sidebar:
  label: Política arquitectónica
---

## Qué declaras {#what-you-declare}

Una política arquitectónica define componentes e indica qué dependencias directas puede utilizar
cada uno. Registra una decisión como «este componente puede depender de estos otros»,
independientemente de la funcionalidad que estés implementando.

Valado no descubre la arquitectura deseada. Tú eliges los nombres, selectores, permisos y
excepciones explícitas.

## Qué aporta un adaptador {#what-an-adapter-supplies}

Un adaptador analiza el código en el contexto de compilación seleccionado y aporta unidades,
dependencias directas y la evidencia que puede obtener. El núcleo evalúa esa información según la
política compilada.

Esa separación mantiene el núcleo independiente del lenguaje. Los adaptadores se encargan del
análisis del lenguaje y sus herramientas de compilación. El núcleo evalúa los permisos
arquitectónicos.

Go y TypeScript usan el mismo modelo de políticas. Selecciona el adaptador al ejecutar el análisis.
El tsconfig define el contexto de un proyecto de TypeScript. Tus reglas declaran qué dependencias
están permitidas. La selección del análisis no se guarda en la política.

## Declara la intención una vez {#declare-intent-once}

Expresa componentes, permisos de dependencia y excepciones explícitas mediante un modelo de
políticas. Conserva esas decisiones cuando cambie la implementación y vincula sus rutas e
identificadores con la misma intención arquitectónica.

Cada adaptador define la granularidad de las unidades de código y la evidencia que aporta. Revisa
ese contrato al asociar el código de tu proyecto con los componentes. Los selectores de capacidades
pueden depender del lenguaje, como en la [API de Go](/es/adapters/go/#supported-capability-checks).
Reutilizar la intención no significa copiar el mismo manifiesto en cualquier proyecto sin adaptarlo.

## Por qué una política separada {#why-a-separate-policy}

- **Intención visible:** revisa el límite de forma independiente del cambio de código.
- **Evaluación coherente:** usa la misma política localmente y en CI.
- **Información precisa:** identifica la dependencia, la regla y la ubicación del código que debes
  corregir.
- **Evolución visible:** compara los cambios de permisos sin confundirlos con diferencias de
  formato YAML.

Las pruebas de arquitectura siguen siendo útiles. Valado las complementa con una política de
dependencias independiente y resultados coherentes. No sustituye las pruebas de comportamiento ni
demuestra propiedades que no puedan comprobarse con la evidencia analizada.

## Cada resultado tiene un alcance {#a-result-has-a-scope}

`pass` significa que el análisis seleccionado se completó y cumple la política. No demuestra que se
haya analizado código en lenguajes no admitidos, dependencias transitivas ni todas las
configuraciones de compilación. Tampoco demuestra que la funcionalidad sea correcta.

La [referencia de políticas](/es/reference/policy/) detalla los permisos. El
[adaptador de Go](/es/adapters/go/) y el de [TypeScript](/es/adapters/typescript/) describen sus
unidades, contextos y evidencia. Los
[límites entre frontend y backend](/es/guides/project-boundaries/) muestran cómo separar los
permisos arquitectónicos de los contextos de TypeScript en una política.

---
title: Una intención, límites claros
description: Entiende el núcleo de políticas, la función de los adaptadores y la separación entre intención arquitectónica y lenguaje.
sidebar:
  label: Política arquitectónica
---

## Qué declaras {#what-you-declare}

Una política arquitectónica nombra componentes y describe sus dependencias directas permitidas.
Registra una decisión como «este componente puede depender de estos otros», independientemente de la
funcionalidad que estés implementando.

Valado no descubre la arquitectura deseada. Tú eliges los nombres, selectores, permisos y
excepciones explícitas.

## Qué aporta un adaptador {#what-an-adapter-supplies}

Un adaptador transforma el código y su contexto de compilación en unidades, dependencias directas y
evidencia compatible. El núcleo evalúa esos hechos según la política compilada.

Esa separación mantiene el núcleo independiente del lenguaje. Los adaptadores se encargan del
análisis del lenguaje y sus herramientas de compilación. El núcleo evalúa los permisos
arquitectónicos.

## Declara la intención una vez {#declare-intent-once}

Expresa componentes, permisos de dependencia y excepciones explícitas mediante un modelo de
políticas. Conserva esas decisiones cuando cambie la implementación y vincula sus rutas e
identificadores con la misma intención arquitectónica.

Cada adaptador define las unidades y la evidencia que admite. Revisa ese contrato al vincular un
proyecto. Los selectores de capacidades pueden depender del lenguaje, como en la
[API de Go](/es/adapters/go/#supported-capability-checks). Reutilizar la intención no significa
copiar el mismo manifiesto en cualquier proyecto sin adaptarlo.

## Por qué una política separada {#why-a-separate-policy}

- **Intención visible:** revisa el límite de forma independiente del cambio de código.
- **Evaluación coherente:** usa la misma política localmente y en CI.
- **Información precisa:** identifica dependencia, regla y ubicación para corregir.
- **Evolución visible:** compara permisos semánticamente, sin confundirlos con diferencias de
  formato YAML.

Las pruebas de arquitectura siguen siendo útiles. Valado las complementa con una política de
dependencias independiente y resultados coherentes. No sustituye las pruebas de comportamiento ni
demuestra propiedades fuera de la evidencia seleccionada.

## Cada resultado tiene un alcance {#a-result-has-a-scope}

`pass` significa que el análisis seleccionado se completó y cumple la política. No demuestra que se
analizaron lenguajes no admitidos, dependencias transitivas, todas las configuraciones de
compilación o la corrección de una funcionalidad.

La [referencia de políticas](/es/reference/policy/) detalla los permisos. El
[adaptador de Go](/es/adapters/go/) describe sus unidades, contexto de compilación y evidencia.

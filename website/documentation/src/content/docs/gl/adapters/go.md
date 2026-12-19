---
title: Adaptador de Go
description: Comproba as importacións directas de Go segundo a túa política arquitectónica, prepara as dependencias e coñece os límites da análise.
sidebar:
  label: Adaptador de Go
---

## Alcance da análise {#analysis-scope}

A compatibilidade con Go está incluída en Valado. Inicializa con `valado init .`. Os comandos de
análise usan Go por defecto. Tamén podes seleccionalo de forma explícita con `--adapter go`.

O adaptador de Go achega información sobre paquetes e importacións ao motor de políticas
independente da linguaxe.

O adaptador analiza as **importacións directas** dos paquetes seleccionados a partir de `go.mod` ou
`go.work` da raíz do repositorio, incluídas as variantes de proba. Un paquete de Go é unha unidade
lóxica de código fonte. Un paquete na raíz seleccionada é `.`.

## Prepara a información local {#prepare-local-evidence}

Debe haber unha cadea de ferramentas de Go dispoñible localmente. Só se aceptan substitucións locais
e espazos de traballo dentro da raíz seleccionada do repositorio. As dependencias necesarias para a
análise deben estar dispoñibles localmente.

Valado non descarga módulos nin cadeas de ferramentas de Go durante a análise. A análise ignora a
configuración e as opcións de Go do usuario, incluídas `GOFLAGS`, e usa o seu propio contorno
controlado sen conexión.

## Comprobacións de capacidades admitidas {#supported-capability-checks}

Unha capacidade pode conceder o uso directo de funcións exportadas, identificadas polo seu nome e
definidas a nivel de paquete, dun paquete de Go seleccionado. `config check` valida a identidade do
paquete, a súa pertenza ao compoñente e a existencia dos membros.

Os tipos, métodos, variables e constantes non se admiten como membros dunha capacidade. Cada uso
rexistrado debe cumprir a declaración da capacidade. Unha excepción ordinaria non substitúe unha
decisión rexida por unha capacidade.

## Límites explícitos {#explicit-limits}

- Non se analizan as dependencias transitivas.
- As importacións de cgo producen información incompleta.
- Un repositorio non baleiro sen `go.mod` nin `go.work` na raíz devolve `root-module-missing` como
  `incomplete` cando se selecciona Go sen esa información de módulo ou espazo de traballo.
- Un resultado satisfactorio aplícase ao contexto de compilación local seleccionado, non a todas
  as configuracións de compilación posibles.
- A excepción para repositorios baleiros só acepta directorios baleiros, a política seleccionada e
  os metadatos de Git da raíz. Calquera outra entrada ou ligazón simbólica fai que se rexeite.

A validación da política comproba a declaración. A análise do código fonte comproba a información
sobre as dependencias. Unha validación satisfactoria non demostra que o código fonte cumpra a
política. Interpreta o resultado da análise dentro do alcance deste adaptador e do contexto de
compilación seleccionado.

Consulta a [semántica das capacidades](/gl/reference/policy/#capabilities) e a
[xestión dos resultados](/gl/guides/findings/#handle-every-result).

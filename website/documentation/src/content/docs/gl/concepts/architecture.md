---
title: Unha intención, límites explícitos
description: Entende o núcleo de políticas, as responsabilidades dos adaptadores e por que a intención arquitectónica se separa da linguaxe de implementación.
sidebar:
  label: Política arquitectónica
---

## Que declaras {#what-you-declare}

Unha política arquitectónica nomea os compoñentes e describe as súas dependencias directas
permitidas. Recolle unha decisión como «este compoñente pode depender destes compoñentes», con
independencia da funcionalidade que se estea a implementar.

Valado non descobre a arquitectura prevista. Ti escolles os nomes dos compoñentes, os selectores,
os permisos e as excepcións explícitas.

## Que achega un adaptador {#what-an-adapter-supplies}

Un adaptador converte o código fonte e o contexto de compilación seleccionado en unidades de código
fonte, arestas de dependencia directa e evidencia admitida. O motor de políticas avalía eses
feitos coa política compilada.

Esa separación mantén o núcleo de políticas independente da linguaxe. Os adaptadores encárganse da
análise sintáctica da linguaxe e das ferramentas de compilación. O motor encárgase de avaliar os
permisos arquitectónicos.

Go e TypeScript usan o mesmo modelo de políticas. `--adapter` selecciona a linguaxe en cada
comando de análise. `--project` permite seleccionar proxectos tsconfig de TypeScript. As túas
regras definen que dependencias se permiten.

## Declara a intención unha vez {#declare-intent-once}

Expresa os compoñentes, os permisos de dependencia e as excepcións explícitas cun modelo de
políticas común. Conserva esas decisións cando cambie a implementación e asocia as súas rutas e
identificadores á mesma intención arquitectónica.

Cada adaptador define a granularidade das unidades de código fonte e a evidencia admitida. Revisa
ese contrato ao asociar unha base de código. Os selectores de capacidades poden depender da
linguaxe, como na [estrutura da API de Go](/gl/adapters/go/#supported-capability-checks). Reutilizar
a intención non significa copiar o mesmo manifesto sen cambios en todos os proxectos.

## Por que usar unha política separada {#why-a-separate-policy}

- **Intención visible:** revisa un límite de forma independente do cambio no código.
- **Avaliación coherente:** usa a mesma política declarada nas comprobacións locais e en CI.
- **Información precisa:** identifica a dependencia, a regra seleccionada e a localización no código
  fonte para corrixilo.
- **Evolución visible:** compara os cambios de permisos semanticamente en vez de revisar diferenzas
  de formato YAML.

As probas de arquitectura seguen sendo útiles. Valado compleméntaas cunha política de dependencias
independente e un contrato de resultados coherente. Non substitúe as probas de comportamento nin
demostra propiedades fóra da evidencia de dependencias seleccionada.

## Todo resultado ten un alcance {#a-result-has-a-scope}

`pass` significa que a análise seleccionada se completou e cumpre a política declarada. Non afirma
nada sobre linguaxes non compatibles, dependencias transitivas, todas as configuracións de
compilación ou a corrección da funcionalidade.

Consulta [a referencia de políticas](/gl/reference/policy/) para coñecer os permisos exactos e os
adaptadores de [Go](/gl/adapters/go/) e [TypeScript](/gl/adapters/typescript/) para as unidades de
código fonte, os contextos de compilación e a evidencia. Os
[límites entre frontend e backend](/gl/guides/project-boundaries/) mostran como unha política separa
os permisos arquitectónicos de varios contextos TypeScript.

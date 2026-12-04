import type { MarketingCopy } from '../types';

export const messages = {
  meta: {
    title: 'Valado · Comprobacións arquitectónicas para axentes de IA',
    description:
      'Declara límites arquitectónicos, dá ao teu axente achados precisos e revisa as correccións coa mesma política. Coñece Valado, políticas arquitectónicas e comprobacións deterministas para desenvolver con axentes.',
    socialDescription:
      'Políticas arquitectónicas independentes da linguaxe e comprobacións deterministas para desenvolver con axentes.',
  },
  nav: {
    main: 'Navegación principal',
    problem: 'O problema',
    story: 'A historia',
    workflow: 'O fluxo de traballo',
    getStarted: 'Comeza',
    open: 'Abrir menú',
    close: 'Pechar menú',
    language: 'Idioma',
    home: 'Inicio de Valado',
    skip: 'Ir ao contido',
    backTop: 'Volver arriba',
    chapters: 'Capítulos da historia',
    chapterShortcuts: 'Atallos aos capítulos',
  },
  hero: {
    eyebrow: 'Política arquitectónica para axentes',
    title: 'O teu axente crea.',
    emphasis: 'Mantén a arquitectura.',
    body: 'Declara límites arquitectónicos. Valado comproba as dependencias segundo a túa política e dá ao teu axente información precisa cando un cambio os cruza.',
    core: 'Núcleo de políticas independente da linguaxe.',
    rules: 'Regras definidas por ti.',
    github: 'Ver en GitHub',
    follow: 'Sigue a historia',
    mascot:
      'Valado, o ourizo que leva un diagrama de dependencias arquitectónicas',
    workflow: 'O fluxo de traballo arquitectónico',
    declare: 'Ti declaras.',
    check: 'Valado comproba.',
    repair: 'O teu axente corrixe.',
    index: 'UNHA HISTORIA, CATRO CAPÍTULOS BREVES',
  },
  problem: {
    eyebrow: 'TODO COMEZA CUN CAMBIO QUE FUNCIONA',
    title: 'O código funciona. Revisa a arquitectura.',
    body: 'Un axente pode completar a tarefa e introducir unha dependencia que a túa arquitectura non permite. Sen unha comprobación explícita, tes que detectala na revisión.',
    steps: [
      {
        title: 'Unha dependencia práctica',
        body: 'O axente reutiliza unha dependencia para completar a tarefa.',
      },
      {
        title: 'Un límite traspasado',
        body: 'O cambio funciona, pero cruza un límite arquitectónico.',
      },
      {
        title: 'Máis revisión manual',
        body: 'Segues a dependencia e volves explicar o límite.',
      },
    ],
    resolution: 'Declara o límite unha vez.',
    emphasis: 'Comproba cada cambio.',
    next: 'Descubre como axuda Valado',
  },
  chapters: {
    story: {
      eyebrow: 'A PREMISA',
      title: 'Código que funciona. Límites claros.',
      body: 'Defines a política arquitectónica. O teu axente fai o cambio. Valado comproba as dependencias de forma independente segundo as túas regras.',
      takeaway: 'Ti estableces as regras. Valado comproba o resultado.',
      nextLabel: 'Seguinte: corrixir un incumprimento',
      label: 'Introdución aos límites arquitectónicos',
      indexLabel: 'A premisa',
      summary:
        'O desenvolvedor declara límites arquitectónicos. O axente implementa unha funcionalidade. Valado comproba as dependencias resultantes segundo a política declarada e sinala un límite traspasado para que o axente corrixa o código.',
    },
    'rule-repair': {
      eyebrow: 'DA REGRA Á CORRECCIÓN',
      title: 'Do incumprimento á corrección.',
      body: 'Valado identifica o ficheiro, a dependencia e a regra incumprida. O teu axente usa ese achado para corrixir o código e volve comprobalo coa mesma política.',
      takeaway: 'O axente corrixe o código. Ti revisas o cambio.',
      nextLabel: 'Seguinte: código ou política?',
      label: 'Regra, incumprimento e corrección',
      indexLabel: 'A corrección',
      summary:
        'Unha regra declarada non permite unha dependencia. O axente introdúcea ao implementar un cambio. Valado identifica o incumprimento. O axente corrixe o código e compróbao coa política sen modificar.',
    },
    'code-policy': {
      eyebrow: 'MANTÉN A DECISIÓN Á VISTA',
      title: 'Un «pass» pode ocultar cambios nas regras.',
      body: 'O mesmo código pode superar a comprobación se flexibilizas unha regra. A comparación semántica de Valado mostra que permisos cambiaron para que revises esa decisión xunto coa implementación.',
      takeaway:
        'Corrixir o código e cambiar a política require revisións separadas.',
      nextLabel: 'Seguinte: comprobacións no fluxo de traballo',
      label: 'Corrixir código ou cambiar a política arquitectónica',
      indexLabel: 'A decisión',
      summary:
        'Corrixir a implementación e flexibilizar unha política son decisións distintas. O mesmo código pode superar a comprobación tras cambiar un permiso. A comparación semántica de políticas fai visible ese cambio para unha revisión arquitectónica separada.',
    },
    workflow: {
      eyebrow: 'COMPROBA ONDE IMPORTA',
      title: 'Guía o axente. Comproba o cambio.',
      body: 'As instrucións expresan a túa intención. Os hooks locais de Git avisan cedo. Unha comprobación en CI avalía a revisión enviada sen depender do axente.',
      takeaway:
        'Valado informa dos incumprimentos. O teu fluxo de traballo controla o que continúa.',
      nextLabel: 'Seguinte: declara o teu primeiro límite',
      label: 'Instrucións, hooks locais de Git e CI obrigatoria',
      indexLabel: 'O fluxo de traballo',
      summary:
        'As instrucións do axente expresan a intención do desenvolvedor. Un hook local de Git pode avisar cedo, pero pódese omitir. Unha comprobación obrigatoria en CI nunha rama protexida é unha barreira máis forte cando se restrinxen as excepcións aplicables. Valado informa do resultado e a configuración do repositorio controla a integración.',
    },
  },
  capabilities: {
    policy: {
      eyebrow: 'DECLARA O QUE PERMITE A TÚA ARQUITECTURA',
      title: 'Converte as túas regras',
      emphasis: 'en comprobacións.',
      body: 'Define os teus compoñentes e as dependencias que poden usar. Valida a política antes de comprobar o código.',
      cta: 'Escribe a túa primeira política',
    },
    feedback: {
      eyebrow: 'INFORMACIÓN PRECISA PARA O SEGUINTE CAMBIO',
      title: 'Dá ao teu axente',
      emphasis: 'achados concretos.',
      body: 'Obtén achados concretos que o teu axente poida inspeccionar, explicar e usar para planificar o seguinte cambio de código.',
      cta: 'Explora os achados estruturados',
    },
    decision: {
      eyebrow: 'COMPARACIÓN SEMÁNTICA DE POLÍTICAS',
      title: 'Revisa tamén os cambios nas regras.',
      emphasis: '',
      body: 'Valado mostra que permisos de dependencia cambiaron. Revísao xunto co código para que unha regra flexibilizada non pase desapercibida.',
      cta: 'Revisa os cambios de política',
    },
  },
  policy: {
    title: 'A TÚA ARQUITECTURA, POR ESCRITO',
    points: [
      'Selectores explícitos de compoñentes',
      'Permisos de dependencia declarados',
      'Validación da política antes da análise',
    ],
  },
  finding: {
    title: 'UN ACHADO PARA AS TÚAS FERRAMENTAS',
    where: 'ONDE',
    location: 'Ficheiro e localización no código',
    what: 'QUE',
    dependency: 'A dependencia e a regra seleccionada',
    why: 'POR QUE',
    decision: 'A decisión do avaliador',
    footer: 'JSON canónico · IDs de achados estables · Explain',
  },
  stamps: {
    repaired: 'Código corrixido.',
    unchanged: 'Política sen cambios.',
    changed: 'Permiso modificado.',
    review: 'Unha revisión separada.',
  },
  ci: {
    title: 'Cando CI pode bloquear a integración',
    body: 'Fai que a comprobación de Valado sexa obrigatoria na rama protexida e restrinxe as excepcións aplicables. Valado informa dos incumprimentos. A configuración do teu repositorio determina se se bloquea a integración.',
  },
  media: {
    brand: 'HISTORIAS DE VALADO',
    recorded: 'Demostración gravada de 45 segundos',
    watch: 'Ver a historia',
    replay: 'Ver de novo',
    play: 'Reproducir',
    replayLabel: 'Volver reproducir',
    duration: '45 s',
    unsupported: 'O teu navegador non pode reproducir este vídeo.',
    download: 'Descarga o MP4.',
    failure: 'Usa os controis do vídeo para reproducilo ou',
    open: 'abre o MP4',
    language: 'Vídeo en inglés',
    summary: 'Le o resumo en galego',
    caveat:
      'Estes exemplos gravados de Go non executan Valado no teu repositorio.',
  },
  installation: {
    title: 'Instala Valado.',
    body: 'Elixe Go ou TypeScript e como instalar Valado. Go vén incluído no núcleo.',
    github: 'Ver o proxecto en GitHub',
    next: 'Seguinte: declara o teu primeiro límite',
    panel: {
      languagesLabel: 'Linguaxe de análise',
      methodsLabel: 'Método de instalación',
      methods: {
        curl: 'Descarga o instalador e execútao con Bash.',
        homebrew:
          'Instala o paquete seleccionado desde o tap de Homebrew de Soulcodex.',
      },
      instruction: 'Executa no teu terminal',
      copy: 'Copiar comando',
      copied: 'Copiado',
      success: 'Comando copiado.',
      failure: 'Selecciona e copia o comando anterior.',
    },
  },
  agentSkill: {
    title: 'Prepara o teu axente.',
    body: 'Dá ao teu axente pautas para declarar límites arquitectónicos e interpretar os achados de Valado.',
    roles: 'A skill guía o teu axente. Valado comproba as dependencias.',
    guide: 'Consulta a guía do axente',
    command: {
      optional: 'Opcional',
      instruction: 'Executa no directorio do teu proxecto',
      copy: 'Copiar comando',
      success: 'Comando copiado.',
      failure: 'Selecciona e copia o comando anterior.',
    },
  },
  start: {
    languagesLabel: 'Linguaxe de análise',
    policyStep: 'Define os compoñentes e as regras en valado.yaml.',
    eyebrow: 'COMEZA CUN LÍMITE DECLARADO',
    title: 'A túa arquitectura.',
    emphasis: 'As túas regras.',
    body: 'Declara os teus límites arquitectónicos. Valado comproba as dependencias segundo esa política e informa dos incumprimentos para que o teu axente poida actuar.',
    cta: 'Comeza con Valado',
    github: 'Explora o código en GitHub',
    terminal: 'PRIMEIRA COMPROBACIÓN',
    after:
      'Inicializa o repositorio, edita valado.yaml e executa as comprobacións:',
    outcome: 'Declara. Valida. Comproba.',
    commandsLabel: 'Copiar os comandos de inicio',
    copy: 'Copiar comandos',
    copied: 'Copiado ✓',
    success: 'Comandos copiados.',
    failure: 'Selecciona e copia as instrucións anteriores.',
  },
  origin: {
    title: { lead: 'Un nome de', emphasis: 'Galicia.' },
    definition:
      'En galego, un valado é un muro baixo ou unha cerca que delimita un espazo.',
    meaning:
      'O nome vincula o proxecto con Galicia e co seu propósito: facer explícitos os límites arquitectónicos.',
    source: 'Definición: Real Academia Galega',
  },
  product: {
    owner: 'As decisións arquitectónicas son túas.',
    roles:
      'Valado comproba a política declarada e informa dos achados. O teu axente fai os cambios de código.',
    alongside:
      'Combina Valado coas probas de arquitectura. Engade ao teu fluxo de desenvolvemento unha política independente, achados coherentes e comparacións semánticas de políticas.',
  },
  footer: {
    nav: 'Navegación do pé de páxina',
    docs: 'Documentación',
    privacy: 'Privacidade',
  },
  notFound: {
    title: 'Páxina non atopada.',
    body: 'Esta páxina non está dispoñible. Volve á historia de Valado.',
    home: 'Ir ao inicio',
  },
} satisfies MarketingCopy;

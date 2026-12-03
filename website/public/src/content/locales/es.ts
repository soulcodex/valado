import type { MarketingCopy } from '../types';

export const messages = {
  meta: {
    title: 'Valado · Comprobaciones arquitectónicas para agentes de IA',
    description:
      'Declara límites arquitectónicos, obtén hallazgos precisos para tu agente y comprueba las correcciones con la misma política. Políticas independientes del lenguaje y comprobaciones deterministas con Valado.',
    socialDescription:
      'Políticas arquitectónicas independientes del lenguaje y comprobaciones deterministas para el desarrollo con agentes.',
  },
  nav: {
    main: 'Navegación principal',
    problem: 'El problema',
    story: 'La historia',
    workflow: 'El flujo de trabajo',
    getStarted: 'Empieza',
    open: 'Abrir menú',
    close: 'Cerrar menú',
    language: 'Idioma',
    home: 'Inicio de Valado',
    skip: 'Saltar al contenido',
    backTop: 'Volver arriba',
    chapters: 'Capítulos de la historia',
    chapterShortcuts: 'Accesos a los capítulos',
  },
  hero: {
    eyebrow: 'Política arquitectónica para agentes',
    title: 'Tu agente construye.',
    emphasis: 'Mantén tu arquitectura',
    body: 'Declara límites arquitectónicos. Valado comprueba dependencias según tu política y da a tu agente información precisa si un cambio los cruza.',
    core: 'Políticas independientes del lenguaje.',
    rules: 'Reglas definidas por el desarrollador.',
    github: 'Ver en GitHub',
    follow: 'Sigue la historia',
    mascot:
      'Valado, el erizo que sostiene un diagrama de dependencias arquitectónicas',
    workflow: 'Cómo se comprueba la arquitectura',
    declare: 'Tú declaras.',
    check: 'Valado verifica.',
    repair: 'Tu agente corrige.',
    index: 'UNA HISTORIA, CUATRO CAPÍTULOS BREVES',
  },
  problem: {
    eyebrow: 'TODO EMPIEZA CON UN CAMBIO QUE FUNCIONA',
    title: 'El código funciona. Revisa su arquitectura.',
    body: 'Un agente puede completar la tarea e introducir una dependencia que tu arquitectura no permite. Sin una comprobación explícita, tienes que detectarla durante la revisión.',
    steps: [
      {
        title: 'Una dependencia práctica',
        body: 'El agente reutiliza una dependencia para completar la tarea.',
      },
      {
        title: 'Un límite traspasado',
        body: 'El cambio cumple su función, pero cruza un límite arquitectónico.',
      },
      {
        title: 'Más revisión manual',
        body: 'Sigues la dependencia y vuelves a explicar el límite.',
      },
    ],
    resolution: 'Declara el límite una vez.',
    emphasis: 'Comprueba cada cambio.',
    next: 'Descubre cómo ayuda Valado',
  },
  chapters: {
    story: {
      eyebrow: 'LA PREMISA',
      title: 'Código que funciona. Límites claros.',
      body: 'Defines la política arquitectónica. Tu agente hace el cambio. Valado verifica las dependencias de forma independiente según tus reglas.',
      takeaway: 'Tú estableces las reglas. Valado comprueba el resultado.',
      nextLabel: 'Siguiente: corregir un incumplimiento',
      label: 'Introducción a los límites arquitectónicos',
      indexLabel: 'La premisa',
      summary:
        'El desarrollador declara los límites arquitectónicos. El agente implementa una funcionalidad. Valado comprueba las dependencias resultantes según la política declarada y señala un límite que se ha cruzado para que el agente pueda corregir el código.',
    },
    'rule-repair': {
      eyebrow: 'DE LA REGLA A LA CORRECCIÓN',
      title: 'Del incumplimiento a la corrección.',
      body: 'Valado identifica el archivo, la dependencia y la regla incumplida. Tu agente usa ese hallazgo para corregir el código y vuelve a comprobarlo con la misma política.',
      takeaway: 'El agente corrige el código. Tú revisas el cambio.',
      nextLabel: 'Siguiente: ¿código o política?',
      label: 'Regla, incumplimiento y corrección',
      indexLabel: 'La corrección',
      summary:
        'Una regla declarada prohíbe una dependencia. El agente la introduce al implementar un cambio. Valado identifica el incumplimiento. El agente corrige el código y lo comprueba sin modificar la política.',
    },
    'code-policy': {
      eyebrow: 'MANTÉN LA DECISIÓN A LA VISTA',
      title: 'Un «pass» puede ocultar cambios en las reglas.',
      body: 'El mismo código puede superar la comprobación si flexibilizas una regla. La comparación semántica de Valado muestra qué permisos han cambiado para que revises esa decisión junto con la implementación.',
      takeaway:
        'La corrección del código y el cambio de política necesitan revisiones separadas.',
      nextLabel: 'Siguiente: comprobaciones en el flujo de trabajo',
      label: 'Corregir código o cambiar la política',
      indexLabel: 'La decisión',
      summary:
        'Corregir la implementación y flexibilizar una política son decisiones distintas. El mismo código puede superar la comprobación tras un cambio de permisos. La comparación semántica de políticas hace visible ese cambio para revisarlo como una decisión arquitectónica independiente.',
    },
    workflow: {
      eyebrow: 'COMPRUEBA DONDE IMPORTA',
      title: 'Guía al agente. Comprueba el cambio.',
      body: 'Las instrucciones expresan tu intención. Los hooks de Git avisan en local. CI comprueba la versión enviada sin depender del agente.',
      takeaway:
        'Valado informa de los incumplimientos. Tu flujo de trabajo controla qué puede continuar.',
      nextLabel: 'Siguiente: declara tu primer límite',
      label: 'Instrucciones, hooks locales de Git y CI obligatorio',
      indexLabel: 'El flujo de trabajo',
      summary:
        'Las instrucciones al agente comunican la intención del desarrollador. Un hook local de Git permite comprobar el cambio antes, pero se puede omitir. Una comprobación obligatoria en CI sobre una rama protegida ofrece un control más sólido cuando se restringen las excepciones que permiten omitirla. Valado informa del resultado y la configuración del repositorio controla la integración.',
    },
  },
  capabilities: {
    policy: {
      eyebrow: 'DECLARA LO QUE PERMITE TU ARQUITECTURA',
      title: 'Convierte tus reglas',
      emphasis: 'en comprobaciones.',
      body: 'Define tus componentes y las dependencias que pueden utilizar. Valida la política antes de comprobar el código.',
      cta: 'Escribe tu primera política',
    },
    feedback: {
      eyebrow: 'INFORMACIÓN PRECISA PARA EL SIGUIENTE CAMBIO',
      title: 'Hallazgos concretos',
      emphasis: 'para tu agente.',
      body: 'Obtén hallazgos concretos que tu agente pueda inspeccionar, explicar y utilizar para planificar el siguiente cambio de código.',
      cta: 'Ver hallazgos estructurados',
    },
    decision: {
      eyebrow: 'COMPARACIÓN SEMÁNTICA DE POLÍTICAS',
      title: 'Revisa también los cambios en las reglas.',
      emphasis: '',
      body: 'Valado muestra qué permisos de dependencia han cambiado. Revisa esos cambios junto con el código para que una regla flexibilizada no pase desapercibida.',
      cta: 'Revisa los cambios de política',
    },
  },
  policy: {
    title: 'TU ARQUITECTURA, POR ESCRITO',
    points: [
      'Selectores explícitos de componentes',
      'Permisos de dependencia declarados',
      'Validación de la política antes del análisis',
    ],
  },
  finding: {
    title: 'HALLAZGOS PARA TUS HERRAMIENTAS',
    where: 'DÓNDE',
    location: 'Archivo y ubicación en el código',
    what: 'QUÉ',
    dependency: 'La dependencia y la regla seleccionada',
    why: 'POR QUÉ',
    decision: 'La decisión del evaluador',
    footer: 'JSON canónico · IDs de hallazgos estables · Explain',
  },
  stamps: {
    repaired: 'Código corregido.',
    unchanged: 'Política sin cambios.',
    changed: 'Permiso modificado.',
    review: 'Revisión por separado.',
  },
  ci: {
    title: 'Cuándo CI puede bloquear la integración',
    body: 'Haz que la comprobación de Valado sea obligatoria en la rama protegida y restringe las excepciones que permiten omitirla. Valado informa de los incumplimientos. La configuración de tu repositorio determina si se bloquea la integración.',
  },
  media: {
    brand: 'HISTORIAS DE VALADO',
    recorded: 'Demostración grabada de 45 segundos',
    watch: 'Ver la historia',
    replay: 'Ver de nuevo',
    play: 'Reproducir',
    replayLabel: 'Volver a reproducir',
    duration: '45 s',
    unsupported: 'Tu navegador no puede reproducir este vídeo.',
    download: 'Descargar el MP4.',
    failure: 'Utiliza los controles del vídeo para reproducirlo o',
    open: 'abre el MP4',
    language: 'Vídeo en inglés',
    summary: 'Leer el resumen en español',
    caveat:
      'Estos ejemplos grabados de Go no ejecutan Valado en tu repositorio.',
  },
  installation: {
    title: 'Instala Valado.',
    body: 'Elige Go o TypeScript y cómo instalar Valado. Go viene incluido en el núcleo.',
    github: 'Ver el proyecto en GitHub',
    next: 'Siguiente: declara tu primer límite',
    panel: {
      languagesLabel: 'Lenguaje de análisis',
      comingSoon: 'Próximamente',
      adapters: {
        go: 'Valado incluye soporte para Go.',
        typescript: 'Añade soporte para TypeScript y TSX a Valado.',
      },
      methodsLabel: 'Método de instalación',
      methods: {
        curl: 'Descarga el instalador y ejecútalo con Bash.',
        homebrew:
          'Instala el paquete elegido desde el tap de Homebrew de Soulcodex.',
      },
      instruction: 'Ejecuta en tu terminal',
      copy: 'Copiar comando',
      copied: 'Copiado',
      success: 'Comando de instalación copiado.',
      failure: 'Selecciona y copia el comando anterior.',
    },
  },
  agentSkill: {
    title: 'Prepara tu agente.',
    body: 'Da a tu agente pautas para declarar límites arquitectónicos e interpretar los hallazgos de Valado.',
    roles: 'La skill guía a tu agente. Valado comprueba las dependencias.',
    guide: 'Consulta la guía del agente',
    command: {
      optional: 'Opcional',
      instruction: 'Ejecuta en el directorio de tu proyecto',
      copy: 'Copiar comando',
      success: 'Comando de instalación de la skill copiado.',
      failure: 'Selecciona y copia el comando anterior.',
    },
  },
  start: {
    languagesLabel: 'Lenguaje de análisis',
    comingSoon: 'Próximamente',
    policyStep: 'Define los componentes y las reglas en valado.yaml.',
    eyebrow: 'EMPIEZA CON UN LÍMITE DECLARADO',
    title: 'Tu arquitectura.',
    emphasis: 'Tus reglas.',
    body: 'Declara tus límites arquitectónicos. Valado comprueba las dependencias según esa política e informa de los incumplimientos para que tu agente pueda actuar.',
    cta: 'Empieza con Valado',
    github: 'Explora el código en GitHub',
    terminal: 'PRIMERA COMPROBACIÓN',
    after:
      'Inicializa el repositorio, edita valado.yaml y ejecuta las comprobaciones:',
    outcome: 'Declara. Valida. Comprueba.',
    commandsLabel: 'Copiar los comandos de inicio',
    copy: 'Copiar comandos',
    copied: 'Copiado ✓',
    success: 'Los comandos de inicio se han copiado al portapapeles.',
    failure: 'Selecciona y copia las instrucciones anteriores.',
  },
  origin: {
    title: { lead: 'Un nombre de', emphasis: 'Galicia.' },
    definition:
      'En gallego, un valado es un muro bajo o una cerca que delimita un espacio.',
    meaning:
      'El nombre vincula el proyecto con Galicia y con su propósito: hacer explícitos los límites arquitectónicos.',
    source: 'Definición: Real Academia Galega',
  },
  product: {
    owner: 'Las decisiones arquitectónicas son tuyas.',
    roles:
      'Valado comprueba la política declarada e informa de los hallazgos. Tu agente realiza los cambios de código.',
    alongside:
      'Combina Valado con las pruebas de arquitectura. Añade a tu flujo de desarrollo una política independiente, hallazgos coherentes y comparaciones semánticas de políticas.',
  },
  footer: {
    nav: 'Navegación del pie de página',
    docs: 'Documentación',
    privacy: 'Privacidad',
  },
  notFound: {
    title: 'Página no encontrada.',
    body: 'Esta página no está disponible. Vuelve a la historia de Valado.',
    home: 'Ir a la página de inicio',
  },
} satisfies MarketingCopy;

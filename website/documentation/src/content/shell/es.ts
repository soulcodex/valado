import type { DocumentationCopy } from '../shell';
export const messages = {
  installation: {
    languagesLabel: 'Lenguaje de análisis',
    methodsLabel: 'Método de instalación',
    methods: {
      curl: 'Descarga el instalador y ejecútalo con Bash.',
      homebrew:
        'Instala el paquete elegido desde el tap de Homebrew de Soulcodex.',
    },
    instruction: 'Ejecuta en tu terminal',
    copy: 'Copiar comando',
    copied: 'Copiado',
    success: 'Comando copiado.',
    failure: 'Selecciona y copia el comando anterior.',
  },
  quickStart: {
    languagesLabel: 'Lenguaje de análisis',
    terminal: 'PRIMERA COMPROBACIÓN',
    after:
      'Inicializa el repositorio, edita valado.yaml y ejecuta las comprobaciones:',
    policyStep: 'Define los componentes y las reglas en valado.yaml.',
    outcome: 'Declara. Valida. Comprueba.',
    commandsLabel: 'Copiar los comandos de inicio',
    copy: 'Copiar comandos',
    copied: 'Copiado',
    success: 'Comandos copiados.',
    failure: 'Selecciona y copia las instrucciones anteriores.',
  },
  agentSkill: {
    optional: 'Opcional',
    instruction: 'Ejecuta en el directorio de tu proyecto',
    copy: 'Copiar comando',
    success: 'Comando copiado.',
    failure: 'Selecciona y copia el comando anterior.',
  },
  learn: 'Empieza con Valado',
  understand: 'Entiende el modelo',
  reference: 'Referencia',
  home: 'Web de Valado',
  mission: 'Tu arquitectura. Tus reglas.',
  mascot:
    'Valado, el erizo que sostiene un diagrama de dependencias arquitectónicas',
  start: 'Ejecuta tu primera comprobación',
  privacy: 'Privacidad',
  notFound: {
    body: 'Esta dirección no tiene una página.',
    link: 'Abre la documentación en español',
  },
} satisfies DocumentationCopy;

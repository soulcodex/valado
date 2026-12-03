import type { DocumentationCopy } from '../shell';
export const messages = {
  installation: {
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
  quickStart: {
    languagesLabel: 'Lenguaje de análisis',
    comingSoon: 'Próximamente',
    terminal: 'PRIMERA COMPROBACIÓN',
    after:
      'Inicializa el repositorio, edita valado.yaml y ejecuta las comprobaciones:',
    policyStep: 'Define los componentes y las reglas en valado.yaml.',
    outcome: 'Declara. Valida. Comprueba.',
    commandsLabel: 'Copiar los comandos de inicio',
    copy: 'Copiar comandos',
    copied: 'Copiado',
    success: 'Comandos de inicio copiados al portapapeles.',
    failure: 'Selecciona y copia las instrucciones anteriores.',
  },
  agentSkill: {
    optional: 'Opcional',
    instruction: 'Ejecuta en el directorio de tu proyecto',
    copy: 'Copiar comando',
    success: 'Comando de instalación de la skill copiado.',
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
} satisfies DocumentationCopy;

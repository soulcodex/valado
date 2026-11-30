import type { DocumentationCopy } from '../shell';
export const messages = {
  installation: {
    methodsLabel: 'Método de instalación',
    methods: {
      curl: 'Descarga el instalador de GitHub y ejecútalo con Bash.',
      homebrew:
        'Instala la fórmula de Valado del tap de Homebrew de Soulcodex.',
    },
    instruction: 'Ejecuta en tu terminal',
    copy: 'Copiar comando',
    copied: 'Copiado',
    success: 'Comando de instalación copiado.',
    failure: 'Selecciona y copia el comando anterior.',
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

import type { DocumentationCopy } from '../shell';

export const messages = {
  codeFrame: {
    copy: 'Copiar',
    copyLabel: 'Copiar este bloque de código',
    copying: 'Copiando…',
    copied: 'Copiado.',
    unavailable: 'Non se pode copiar. Selecciona e copia o código de abaixo.',
    failed: 'Non se puido copiar. Selecciona e copia o código de abaixo.',
    plainText: 'Texto sen formato',
    kinds: {
      commands: 'Comandos',
      manifest: 'Manifesto completo',
      fragment: 'Fragmento',
      output: 'Saída esperada',
      code: 'Código',
    },
  },
  installation: {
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
  quickStart: {
    languagesLabel: 'Linguaxe de análise',
    terminal: 'PRIMEIRA COMPROBACIÓN',
    after:
      'Inicializa o repositorio, edita valado.yaml e executa as comprobacións:',
    policyStep: 'Define os compoñentes e as regras en valado.yaml.',
    outcome: 'Declara. Valida. Comproba.',
    commandsLabel: 'Copiar os comandos de inicio',
    copy: 'Copiar comandos',
    copied: 'Copiado',
    success: 'Comandos copiados.',
    failure: 'Selecciona e copia as instrucións anteriores.',
  },
  agentSkill: {
    optional: 'Opcional',
    instruction: 'Executa no directorio do teu proxecto',
    copy: 'Copiar comando',
    success: 'Comando copiado.',
    failure: 'Selecciona e copia o comando anterior.',
  },
  learn: 'Comeza a usar Valado',
  understand: 'Entende o modelo',
  reference: 'Referencia',
  home: 'Web de Valado',
  mission: 'A túa arquitectura. As túas regras.',
  mascot:
    'Valado, o ourizo que sostén un diagrama de dependencias arquitectónicas',
  start: 'Fai a primeira comprobación',
  privacy: 'Privacidade',
  notFound: {
    body: 'Neste enderezo non hai ningunha páxina de documentación.',
    link: 'Abre a documentación en galego',
  },
} satisfies DocumentationCopy;

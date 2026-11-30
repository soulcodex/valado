import type { DocumentationCopy } from '../shell';
export const messages = {
  installation: {
    methodsLabel: 'Installation method',
    methods: {
      curl: 'Download the installer from GitHub and run it with Bash.',
      homebrew: 'Install the Valado formula from the Soulcodex Homebrew tap.',
    },
    instruction: 'Run in your terminal',
    copy: 'Copy command',
    copied: 'Copied',
    success: 'Installation command copied.',
    failure: 'Select and copy the command above.',
  },
  agentSkill: {
    optional: 'Optional',
    instruction: 'Run from your project directory',
    copy: 'Copy command',
    success: 'Skill installation command copied.',
    failure: 'Select and copy the command above.',
  },
  learn: 'Start building',
  understand: 'Understand the model',
  reference: 'Reference',
  home: 'Valado website',
  mission: 'Your architecture. Your rules.',
  mascot: 'Valado, the hedgehog holding an architectural dependency diagram',
  start: 'Run your first check',
  privacy: 'Privacy',
} satisfies DocumentationCopy;

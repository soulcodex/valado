import type { BoundaryCopy } from './types';

export const boundary = {
  title: 'O cambio funciona.',
  emphasis: 'Pode cruzar un límite.',
  body: 'Unha dependencia nova pode cruzar un límite arquitectónico sen romper a funcionalidade. Declara que permites. Valado comproba o cambio.',
  cta: 'Explora a política arquitectónica',
  ownership: ['Ti defines a regra.', 'Valado comproba a revisión.'],
  ruleLabel: 'O límite declarado',
  rule: 'A UI compartida non depende do estado dunha funcionalidade.',
  diagram:
    'A UI dunha funcionalidade pode usar a UI compartida e o seu propio estado. Unha dependencia da UI compartida ao estado da funcionalidade cruza o límite declarado.',
  layers: {
    feature: { caption: 'Interface de usuario', title: 'Funcionalidade' },
    shared: { caption: 'Reutilizable', title: 'UI compartida' },
    state: { caption: 'Da funcionalidade', title: 'Estado' },
  },
  allowed: 'Permitida',
  forbidden: 'Dependencia non permitida',
  change: 'Explora o exemplo',
  revisions: {
    original: {
      label: 'Arquitectura',
      compactLabel: 'Inicio',
      title: 'Dependencias permitidas',
      body: 'A UI da funcionalidade pode usar a UI compartida e o seu propio estado.',
    },
    violation: {
      label: 'Nova dependencia',
      compactLabel: 'Importar',
      title: 'Límite incumprido',
      body: 'A UI compartida importa o estado da funcionalidade. Valado informa do incumprimento.',
    },
    repaired: {
      label: 'Corrixir código',
      compactLabel: 'Corrixir',
      title: 'Límite restablecido',
      body: 'O axente elimina a dependencia. A regra declarada non cambia.',
    },
  },
  playback: {
    replay: 'Repetir secuencia',
    pause: 'Pausar secuencia',
    resume: 'Continuar secuencia',
    next: 'Amosar seguinte paso',
  },
} as const satisfies BoundaryCopy;

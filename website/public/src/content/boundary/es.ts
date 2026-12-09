import type { BoundaryCopy } from './types';

export const boundary = {
  title: 'El cambio funciona.',
  emphasis: 'Puede cruzar un límite.',
  body: 'Una dependencia nueva puede cruzar un límite arquitectónico sin romper la funcionalidad. Declara qué permites. Valado comprueba el cambio.',
  cta: 'Explora la política arquitectónica',
  ownership: ['Tú defines la regla.', 'Valado comprueba la revisión.'],
  ruleLabel: 'El límite declarado',
  rule: 'La UI compartida no depende del estado de una funcionalidad.',
  diagram:
    'La UI de una funcionalidad puede usar la UI compartida y su propio estado. Una dependencia de la UI compartida al estado de la funcionalidad cruza el límite declarado.',
  layers: {
    feature: { caption: 'Interfaz de usuario', title: 'Funcionalidad' },
    shared: { caption: 'Reutilizable', title: 'UI compartida' },
    state: { caption: 'Propio de la funcionalidad', title: 'Estado' },
  },
  allowed: 'Permitida',
  forbidden: 'Dependencia no permitida',
  change: 'Explora el ejemplo',
  revisions: {
    original: {
      label: 'Arquitectura',
      compactLabel: 'Inicio',
      title: 'Dependencias permitidas',
      body: 'La UI de la funcionalidad puede usar la UI compartida y su propio estado.',
    },
    violation: {
      label: 'Añadir dependencia',
      compactLabel: 'Importar',
      title: 'Límite incumplido',
      body: 'La UI compartida importa el estado de la funcionalidad. Valado informa del incumplimiento.',
    },
    repaired: {
      label: 'Corregir código',
      compactLabel: 'Corregir',
      title: 'Límite restablecido',
      body: 'El agente elimina la dependencia. La regla declarada no cambia.',
    },
  },
  playback: {
    replay: 'Repetir secuencia',
    pause: 'Pausar secuencia',
    resume: 'Continuar secuencia',
    next: 'Mostrar siguiente paso',
  },
} as const satisfies BoundaryCopy;

import type { FitnessCopy } from './types';

export const fitness = {
  definition:
    'Una fitness function comprueba si el software sigue cumpliendo un objetivo arquitectónico a medida que cambia.',
  application:
    'Con Valado, declara qué dependencias permite tu arquitectura y comprueba cada cambio con esa política.',
  cta: 'Qué es una fitness function',
  ownership: ['Tú defines la regla.', 'Valado comprueba la revisión.'],
  enforcement:
    'Para hacer cumplir el límite, exige la comprobación en CI y restringe las vías para omitirla.',
  enforcementLink: 'Cómo se aplica el límite',
  example: {
    boundaryLabel: 'El límite declarado',
    boundary: 'La UI compartida no depende del estado de una funcionalidad.',
    unchanged: 'La misma política en todos los casos',
    diagram:
      'Board puede usar Badge y useBoard. Importar useBoard desde Badge incumple el límite declarado para la UI compartida.',
    boardRole: 'UI de la funcionalidad',
    badgeRole: 'UI compartida',
    hookRole: 'Estado de la funcionalidad',
    newImport: 'Nueva importación',
    change: 'Prueba un cambio de código',
    revisions: {
      original: {
        label: 'Código inicial',
        title: 'Límite respetado.',
        body: 'Board usa el hook y muestra Badge. La UI compartida sigue siendo independiente.',
      },
      violation: {
        label: 'Nueva dependencia',
        title: 'Límite incumplido.',
        body: 'Badge importa useBoard. La UI compartida pasa a depender del estado de la funcionalidad.',
      },
      repaired: {
        label: 'Código corregido',
        title: 'Código corregido. Misma política.',
        body: 'Board conserva el estado y pasa una etiqueta a Badge. La regla no cambia.',
      },
    },
  },
} as const satisfies FitnessCopy;

import type { FitnessCopy } from './types';

export const fitness = {
  definition:
    'Unha fitness function comproba se o software segue cumprindo un obxectivo arquitectónico a medida que cambia.',
  application:
    'Con Valado, declara que dependencias permite a túa arquitectura e comproba cada cambio con esa política.',
  cta: 'Que é unha fitness function',
  ownership: ['Ti defines a regra.', 'Valado comproba a revisión.'],
  enforcement:
    'Para facer cumprir o límite, esixe a comprobación en CI e restrinxe as vías para omitila.',
  enforcementLink: 'Como se aplica o límite',
  example: {
    boundaryLabel: 'O límite declarado',
    boundary: 'A UI compartida non depende do estado dunha funcionalidade.',
    unchanged: 'A mesma política en todos os casos',
    diagram:
      'Board pode usar Badge e useBoard. Importar useBoard desde Badge incumpre o límite declarado para a UI compartida.',
    boardRole: 'UI da funcionalidade',
    badgeRole: 'UI compartida',
    hookRole: 'Estado da funcionalidade',
    newImport: 'Nova importación',
    change: 'Proba un cambio de código',
    revisions: {
      original: {
        label: 'Código inicial',
        title: 'Límite respectado.',
        body: 'Board usa o hook e amosa Badge. A UI compartida segue sendo independente.',
      },
      violation: {
        label: 'Nova dependencia',
        title: 'Límite incumprido.',
        body: 'Badge importa useBoard. A UI compartida pasa a depender do estado da funcionalidade.',
      },
      repaired: {
        label: 'Código corrixido',
        title: 'Código corrixido. Mesma política.',
        body: 'Board conserva o estado e pasa unha etiqueta a Badge. A regra non cambia.',
      },
    },
  },
} as const satisfies FitnessCopy;

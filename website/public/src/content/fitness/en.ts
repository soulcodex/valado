import type { FitnessCopy } from './types';

export const fitness = {
  definition:
    'A fitness function checks whether your software still meets an architectural goal as it changes.',
  application:
    'With Valado, declare dependency boundaries in policy and evaluate each change against them.',
  cta: 'Understand fitness functions',
  ownership: ['You own the rule.', 'Valado checks the revision.'],
  enforcement:
    'Require the CI check and restrict bypasses to enforce the boundary.',
  enforcementLink: 'How enforcement works',
  example: {
    boundaryLabel: 'The declared boundary',
    boundary: 'Shared UI stays independent of feature state.',
    unchanged: 'Same policy in every state',
    diagram:
      'Board may depend on Badge and useBoard. Badge importing useBoard crosses the declared shared UI boundary.',
    boardRole: 'Feature UI',
    badgeRole: 'Shared UI',
    hookRole: 'Feature state',
    newImport: 'New import',
    change: 'Try a code change',
    revisions: {
      original: {
        label: 'Original code',
        title: 'Boundary respected.',
        body: 'Board uses the hook and renders Badge. Shared UI stays independent.',
      },
      violation: {
        label: 'New dependency',
        title: 'Boundary crossed.',
        body: 'Badge imports useBoard. Shared UI now depends on feature state.',
      },
      repaired: {
        label: 'Code repaired',
        title: 'Code repaired. Policy kept.',
        body: 'Board keeps the state and passes a label to Badge. The rule stays unchanged.',
      },
    },
  },
} as const satisfies FitnessCopy;

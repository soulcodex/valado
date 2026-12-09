import type { BoundaryCopy } from './types';

export const boundary = {
  title: 'A feature can work.',
  emphasis: 'A boundary can still break.',
  body: 'A new dependency can cross an architectural boundary without breaking the feature. Declare what is allowed. Valado checks what changed.',
  cta: 'Explore architectural policy',
  ownership: ['You own the rule.', 'Valado checks the revision.'],
  ruleLabel: 'The declared boundary',
  rule: 'Shared UI stays independent of feature state.',
  diagram:
    'Feature UI can use shared UI and feature state. A dependency from shared UI to feature state crosses the declared boundary.',
  layers: {
    feature: { caption: 'Owns the feature', title: 'Feature UI' },
    shared: { caption: 'Reusable by design', title: 'Shared UI' },
    state: { caption: 'Belongs to the feature', title: 'Feature state' },
  },
  allowed: 'Allowed',
  forbidden: 'Forbidden dependency',
  change: 'Explore the example',
  revisions: {
    original: {
      label: 'Architecture',
      compactLabel: 'Original',
      title: 'Allowed dependencies',
      body: 'Feature UI can use both shared UI and feature state.',
    },
    violation: {
      label: 'Add dependency',
      compactLabel: 'New import',
      title: 'Boundary crossed',
      body: 'Shared UI now imports feature state. Valado reports the crossed boundary.',
    },
    repaired: {
      label: 'Repair code',
      compactLabel: 'Repair',
      title: 'Boundary restored',
      body: 'The agent removes the dependency. The declared rule stays the same.',
    },
  },
  playback: {
    replay: 'Replay sequence',
    pause: 'Pause sequence',
    resume: 'Resume sequence',
    next: 'Show next step',
  },
} as const satisfies BoundaryCopy;

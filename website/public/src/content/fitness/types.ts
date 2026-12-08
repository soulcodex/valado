export const fitnessRevisions = ['original', 'violation', 'repaired'] as const;
export type FitnessRevision = (typeof fitnessRevisions)[number];
export const initialFitnessRevision: FitnessRevision = 'violation';

export interface FitnessExampleCopy {
  readonly boundaryLabel: string;
  readonly boundary: string;
  readonly unchanged: string;
  readonly diagram: string;
  readonly boardRole: string;
  readonly badgeRole: string;
  readonly hookRole: string;
  readonly newImport: string;
  readonly change: string;
  readonly revisions: Readonly<
    Record<FitnessRevision, { label: string; title: string; body: string }>
  >;
}

export interface FitnessCopy {
  readonly definition: string;
  readonly application: string;
  readonly cta: string;
  readonly ownership: readonly string[];
  readonly enforcement: string;
  readonly enforcementLink: string;
  readonly example: FitnessExampleCopy;
}

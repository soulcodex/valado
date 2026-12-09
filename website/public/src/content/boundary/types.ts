export const boundaryRevisions = ['original', 'violation', 'repaired'] as const;
export type BoundaryRevision = (typeof boundaryRevisions)[number];
export const initialBoundaryRevision: BoundaryRevision = 'violation';

export interface BoundaryCopy {
  readonly title: string;
  readonly emphasis: string;
  readonly body: string;
  readonly cta: string;
  readonly ownership: readonly string[];
  readonly ruleLabel: string;
  readonly rule: string;
  readonly diagram: string;
  readonly layers: Readonly<
    Record<'feature' | 'shared' | 'state', { caption: string; title: string }>
  >;
  readonly allowed: string;
  readonly forbidden: string;
  readonly change: string;
  readonly revisions: Readonly<
    Record<
      BoundaryRevision,
      { label: string; compactLabel: string; title: string; body: string }
    >
  >;
  readonly playback: {
    readonly replay: string;
    readonly pause: string;
    readonly resume: string;
    readonly next: string;
  };
}

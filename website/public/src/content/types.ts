import type { InstallationCopy } from '@shared/installation';
import type { AgentSkillCommandCopy } from '@shared/agentSkill';
export type ChapterId = 'story' | 'rule-repair' | 'code-policy' | 'workflow';
export type CapabilityId = 'policy' | 'feedback' | 'decision';

export type ChapterCopy = {
  readonly eyebrow: string;
  readonly title: string;
  readonly body: string;
  readonly takeaway: string;
  readonly nextLabel: string;
  readonly label: string;
  readonly indexLabel: string;
  readonly summary: string;
};

export type MarketingCopy = {
  readonly meta: {
    title: string;
    description: string;
    socialDescription: string;
  };
  readonly nav: {
    main: string;
    problem: string;
    story: string;
    workflow: string;
    getStarted: string;
    open: string;
    close: string;
    language: string;
    home: string;
    skip: string;
    backTop: string;
    chapters: string;
    chapterShortcuts: string;
  };
  readonly hero: {
    eyebrow: string;
    title: string;
    emphasis: string;
    body: string;
    core: string;
    rules: string;
    github: string;
    follow: string;
    mascot: string;
    workflow: string;
    declare: string;
    check: string;
    repair: string;
    index: string;
  };
  readonly problem: {
    eyebrow: string;
    title: string;
    body: string;
    steps: readonly { title: string; body: string }[];
    resolution: string;
    emphasis: string;
    next: string;
  };
  readonly chapters: Readonly<Record<ChapterId, ChapterCopy>>;
  readonly capabilities: Readonly<
    Record<
      CapabilityId,
      {
        eyebrow: string;
        title: string;
        emphasis: string;
        body: string;
        cta: string;
      }
    >
  >;
  readonly policy: { title: string; points: readonly string[] };
  readonly finding: {
    title: string;
    where: string;
    location: string;
    what: string;
    dependency: string;
    why: string;
    decision: string;
    footer: string;
  };
  readonly stamps: {
    repaired: string;
    unchanged: string;
    changed: string;
    review: string;
  };
  readonly ci: { title: string; body: string };
  readonly media: {
    brand: string;
    recorded: string;
    watch: string;
    replay: string;
    play: string;
    replayLabel: string;
    duration: string;
    unsupported: string;
    download: string;
    failure: string;
    open: string;
    language: string;
    summary: string;
    caveat: string;
  };
  readonly installation: {
    readonly title: string;
    readonly body: string;
    readonly github: string;
    readonly next: string;
    readonly panel: InstallationCopy;
  };
  readonly agentSkill: {
    readonly title: string;
    readonly body: string;
    readonly roles: string;
    readonly guide: string;
    readonly command: AgentSkillCommandCopy;
  };
  readonly start: {
    eyebrow: string;
    title: string;
    emphasis: string;
    body: string;
    cta: string;
    github: string;
    terminal: string;
    after: string;
    outcome: string;
    commandsLabel: string;
    copy: string;
    copied: string;
    success: string;
    failure: string;
  };
  readonly product: { owner: string; roles: string; alongside: string };
  readonly origin: {
    readonly title: { readonly lead: string; readonly emphasis: string };
    readonly definition: string;
    readonly meaning: string;
    readonly source: string;
  };
  readonly footer: { nav: string; docs: string; privacy: string };
  readonly notFound: { title: string; body: string; home: string };
};

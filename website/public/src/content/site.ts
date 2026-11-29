import type { ChapterId } from './types';
import { project } from '@shared/site';

export const site = {
  github: project.repository,
  documentation: project.documentation,
  owner: project.owner,
  nameOriginDictionary: 'https://academia.gal/dicionario/-/termo/valado',
  quickStart: 'valado init .\nvalado config check .\nvalado check .',
} as const;

export const storyChapters = [
  { id: 'story', slug: '01-overview', number: '01', next: 'rule-repair' },
  {
    id: 'rule-repair',
    slug: '02-rule-repair',
    number: '02',
    next: 'code-policy',
  },
  { id: 'code-policy', slug: '03-code-policy', number: '03', next: 'workflow' },
  { id: 'workflow', slug: '04-workflow', number: '04', next: 'get-started' },
] as const satisfies readonly {
  id: ChapterId;
  slug: string;
  number: string;
  next: string;
}[];

export type StoryChapter = (typeof storyChapters)[number];

import type { ChapterId } from './types';
import { defaultLocale, type Locale } from '@shared/i18n/locales';

export const site = {
  github: 'https://github.com/soulcodex/valado',
  documentation: 'https://docs.valado.soulcodex.link',
  owner: 'soulcodex',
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
export type DocumentationPage = 'start' | 'policy' | 'findings' | 'policyDiff';
const documentationPaths: Record<DocumentationPage, string> = {
  start: 'guides/getting-started/',
  policy: 'guides/first-policy/',
  findings: 'guides/findings/',
  policyDiff: 'guides/policy-diff/',
};

export function docsLink(locale: Locale, page: DocumentationPage): string {
  const prefix = locale === defaultLocale ? '' : `${locale}/`;
  return new URL(
    `${prefix}${documentationPaths[page]}`,
    `${site.documentation}/`,
  ).href;
}

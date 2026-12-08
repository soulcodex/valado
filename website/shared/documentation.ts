import { localePath, type Locale } from './i18n/locales';
import { project } from './site';

export const documentationPaths = {
  overview: '',
  installation: 'guides/installation/',
  agentSkill: 'guides/agent-skill/',
  start: 'guides/getting-started/',
  policy: 'guides/first-policy/',
  projectBoundaries: 'guides/project-boundaries/',
  reactBoundaries: 'guides/react-boundaries/',
  findings: 'guides/findings/',
  policyDiff: 'guides/policy-diff/',
  workflow: 'guides/workflow/',
  architecture: 'concepts/architecture/',
  fitnessFunctions: 'concepts/fitness-functions/',
  go: 'adapters/go/',
  typescript: 'adapters/typescript/',
  cli: 'reference/cli/',
  manifest: 'reference/policy/',
} as const;
export type DocumentationPage = keyof typeof documentationPaths;

export function documentationPath(
  locale: Locale,
  page: DocumentationPage,
): string {
  return `${localePath(locale)}${documentationPaths[page]}`;
}

export function docsLink(locale: Locale, page: DocumentationPage): string {
  return new URL(documentationPath(locale, page), project.documentation).href;
}

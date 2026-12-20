import { isLocale } from '@shared/i18n/locales';
import type { InstallationCopy, QuickStartCopy } from '@shared/installation';
import type { AgentSkillCommandCopy } from '@shared/agent-skill';
import type { CodeFrameCopy } from '../code-frames/types';

export type DocumentationCopy = {
  readonly codeFrame: CodeFrameCopy;
  readonly installation: InstallationCopy;
  readonly quickStart: QuickStartCopy;
  readonly agentSkill: AgentSkillCommandCopy;
  readonly learn: string;
  readonly understand: string;
  readonly reference: string;
  readonly home: string;
  readonly mission: string;
  readonly mascot: string;
  readonly start: string;
  readonly privacy: string;
  readonly notFound: {
    readonly body: string;
    readonly link: string;
  };
};

const modules = import.meta.glob<{ messages: DocumentationCopy }>(
  './shell/*.ts',
  { eager: true },
);

export function documentationCopy(language: string): DocumentationCopy {
  if (!isLocale(language))
    throw new Error(`Unsupported documentation language: ${language}`);
  const catalog = modules[`./shell/${language}.ts`];
  if (!catalog)
    throw new Error(
      `Missing documentation catalog: src/content/shell/${language}.ts`,
    );
  return catalog.messages;
}

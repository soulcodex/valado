import { isLocale } from '@shared/i18n/locales';

export type DocumentationCopy = {
  readonly learn: string;
  readonly understand: string;
  readonly reference: string;
  readonly home: string;
  readonly mission: string;
  readonly mascot: string;
  readonly start: string;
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

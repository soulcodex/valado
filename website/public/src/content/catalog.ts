import { localeIds, type Locale } from '@shared/i18n/locales';
import type { MarketingCopy } from './types';

const catalogs = import.meta.glob<{ messages: MarketingCopy }>(
  './locales/*.ts',
  { eager: true },
);

for (const locale of localeIds) {
  if (!catalogs[`./locales/${locale}.ts`]) {
    throw new Error(
      `Missing marketing translation: src/content/locales/${locale}.ts`,
    );
  }
}

export function getCopy(locale: Locale): MarketingCopy {
  const catalog = catalogs[`./locales/${locale}.ts`];
  if (!catalog) throw new Error(`Missing marketing catalog for ${locale}`);
  return catalog.messages;
}

import { localeIds, type Locale } from '@shared/i18n/locales';
import type { PrivacyCopy } from './types';

const catalogs = import.meta.glob<{ messages: PrivacyCopy }>('./locales/*.ts', {
  eager: true,
});

for (const locale of localeIds) {
  if (!catalogs[`./locales/${locale}.ts`])
    throw new Error(
      `Missing privacy translation: privacy/locales/${locale}.ts`,
    );
}

export function getPrivacyCopy(locale: Locale): PrivacyCopy {
  const catalog = catalogs[`./locales/${locale}.ts`];
  if (!catalog) throw new Error(`Missing privacy catalog for ${locale}`);
  return catalog.messages;
}

type LocaleDefinition = {
  readonly name: string;
  readonly shortLabel: string;
};

export const locales = {
  en: { name: 'English', shortLabel: 'EN' },
  es: { name: 'Español', shortLabel: 'ES' },
  gl: { name: 'Galego', shortLabel: 'GL' },
} as const satisfies Record<string, LocaleDefinition>;

export type Locale = keyof typeof locales;
export const defaultLocale: Locale = 'en';
export const localeIds = Object.keys(locales) as Locale[];

export function isLocale(value: string): value is Locale {
  return Object.hasOwn(locales, value);
}

export function localePath(locale: Locale): string {
  return locale === defaultLocale ? '/' : `/${locale}/`;
}

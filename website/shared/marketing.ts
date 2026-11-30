import { localePath, type Locale } from './i18n/locales';
import { project } from './site';

const marketingPaths = {
  home: '',
  privacy: 'privacy/',
} as const;

export type MarketingPage = keyof typeof marketingPaths;

export function marketingPath(locale: Locale, page: MarketingPage): string {
  return `${localePath(locale)}${marketingPaths[page]}`;
}

export function marketingLink(locale: Locale, page: MarketingPage): string {
  return new URL(marketingPath(locale, page), project.marketing).href;
}

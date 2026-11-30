import type { PrivacyReference, PrivacySection } from './types';

export const privacyNotice = {
  revisedOn: '2026-11-30',
} as const;

export const privacyOperator = {
  name: 'Roberto Jose Garcia Navarro',
  email: 'valado@soulcodex.link',
} as const;

export const privacySections = [
  'operator',
  'data',
  'purpose',
  'cookies',
  'hosting',
  'retention',
  'rights',
] as const satisfies readonly PrivacySection[];

export const privacyReferences = {
  contact: `mailto:${privacyOperator.email}`,
  provider: 'https://www.cloudflare.com/privacypolicy/',
  transfers: 'https://www.cloudflare.com/cloudflare-customer-dpa/',
  cookies:
    'https://developers.cloudflare.com/fundamentals/reference/policies-compliances/cloudflare-cookies/',
  accessCookies:
    'https://developers.cloudflare.com/cloudflare-one/access-controls/applications/http-apps/authorization-cookie/',
  accessLogs: 'https://developers.cloudflare.com/cloudflare-one/insights/logs/',
  authority: 'https://www.aepd.es/derechos-y-deberes/conoce-tus-derechos',
  logs: 'https://developers.cloudflare.com/workers/observability/logs/workers-logs/',
  traces: 'https://developers.cloudflare.com/workers/observability/traces/',
} as const satisfies Record<PrivacyReference, string>;

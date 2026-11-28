const origins = {
  production: {
    marketing: 'https://valado.soulcodex.link',
    documentation: 'https://docs.valado.soulcodex.link',
  },
  staging: {
    marketing: 'https://valado-public-staging.robertojosegn55.workers.dev',
    documentation:
      'https://valado-documentation-staging.robertojosegn55.workers.dev',
  },
} as const;
const target = process.env['WEBSITE_DEPLOYMENT_TARGET'] ?? 'production';
if (target !== 'production' && target !== 'staging')
  throw new Error(`Unsupported website deployment target: ${target}`);

export const deployment = {
  target,
  indexable: target === 'production',
  headers:
    target === 'staging' ? '/*\n  X-Robots-Tag: noindex, nofollow\n' : '',
} as const;

export const project = {
  name: 'Valado',
  owner: 'soulcodex',
  repository: 'https://github.com/soulcodex/valado',
  ...origins[target],
} as const;

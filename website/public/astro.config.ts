import { defineConfig } from 'astro/config';
import sitemap from '@astrojs/sitemap';
import { defaultLocale, localeIds } from '../shared/i18n/locales';

export default defineConfig({
  site: 'https://valado.soulcodex.link',
  output: 'static',
  publicDir: './static',
  trailingSlash: 'always',
  devToolbar: { enabled: false },
  integrations: [sitemap({ filter: (page) => !page.endsWith('/404/') })],
  i18n: {
    defaultLocale,
    locales: localeIds,
    routing: { prefixDefaultLocale: false },
  },
});

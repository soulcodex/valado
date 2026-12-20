import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import { unified } from '@astrojs/markdown-remark';
import { defaultLocale, localeIds, locales } from '../shared/i18n/locales';
import { project } from '../shared/site';
import { deploymentHeaders } from '../shared/hosting';
import type { DocumentationCopy } from './src/content/shell';
import { stableHeadings } from './src/content/stable-headings';
import { documentationCodeFrames } from './src/code-frames/integration';
import { documentationCodeTheme } from './src/code-frames/theme';

const navigationSections = ['learn', 'understand', 'reference'] as const;
type NavigationSection = (typeof navigationSections)[number];
type NavigationCopy = Pick<DocumentationCopy, NavigationSection>;

function isNavigationCopy(value: unknown): value is NavigationCopy {
  return (
    typeof value === 'object' &&
    value !== null &&
    navigationSections.every(
      (section) =>
        section in value && typeof Reflect.get(value, section) === 'string',
    )
  );
}

const catalogs = new Map(
  await Promise.all(
    localeIds.map(async (locale) => {
      const module: unknown = await import(`./src/content/shell/${locale}.ts`);
      if (
        typeof module !== 'object' ||
        module === null ||
        !('messages' in module) ||
        !isNavigationCopy(module.messages)
      )
        throw new Error(`Invalid documentation navigation catalog: ${locale}`);
      return [locale, module.messages] as const;
    }),
  ),
);
const copy = catalogs.get(defaultLocale)!;
const translations = (key: NavigationSection) =>
  Object.fromEntries(
    localeIds.map((locale) => [locale, catalogs.get(locale)![key]]),
  );

export default defineConfig({
  site: project.documentation,
  output: 'static',
  publicDir: './static',
  trailingSlash: 'always',
  devToolbar: { enabled: false },
  markdown: {
    processor: unified({ rehypePlugins: [stableHeadings] }),
    shikiConfig: { theme: documentationCodeTheme },
  },
  integrations: [
    deploymentHeaders(),
    starlight({
      plugins: [documentationCodeFrames()],
      title: 'Valado',
      description:
        'Declare architectural boundaries. Check changes against your policy.',
      logo: {
        src: '../shared/assets/valado-name.webp',
        alt: 'Valado',
        replacesTitle: true,
      },
      defaultLocale: 'root',
      locales: Object.fromEntries(
        localeIds.map((locale) => [
          locale === defaultLocale ? 'root' : locale,
          { lang: locale, label: locales[locale].name },
        ]),
      ),
      sidebar: [
        { slug: 'index' },
        {
          label: copy.learn,
          translations: translations('learn'),
          items: [
            { slug: 'guides/installation' },
            { slug: 'guides/agent-skill' },
            { slug: 'guides/getting-started' },
            { slug: 'guides/first-policy' },
            { slug: 'guides/project-boundaries' },
            { slug: 'guides/react-boundaries' },
            { slug: 'guides/findings' },
            { slug: 'guides/policy-diff' },
            { slug: 'guides/workflow' },
          ],
        },
        {
          label: copy.understand,
          translations: translations('understand'),
          items: [
            { slug: 'concepts/architecture' },
            { slug: 'concepts/fitness-functions' },
            { slug: 'adapters/go' },
            { slug: 'adapters/typescript' },
          ],
        },
        {
          label: copy.reference,
          translations: translations('reference'),
          items: [{ slug: 'reference/cli' }, { slug: 'reference/policy' }],
        },
      ],
      social: [{ icon: 'github', label: 'GitHub', href: project.repository }],
      customCss: ['../shared/styles/tokens.css', './src/styles/theme.css'],
      components: {
        ThemeSelect: './src/components/no-theme-select.astro',
        ThemeProvider: './src/components/theme-provider.astro',
        Footer: './src/components/documentation-footer.astro',
        LanguageSelect: './src/components/language-select.astro',
      },
      routeMiddleware: './src/route-data.ts',
      expressiveCode: false,
      credits: false,
      lastUpdated: false,
    }),
  ],
});

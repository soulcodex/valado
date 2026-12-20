import { fileURLToPath } from 'node:url';
import type { StarlightPlugin } from '@astrojs/starlight/types';
import { isUnifiedProcessor } from '@astrojs/markdown-remark';
import { isLocale, localeIds } from '../../../shared/i18n/locales';
import { captureCodeFrames, renderCodeFrames } from './markdown';
import { codeFrameKinds, type CodeFrameCopy } from './types';

function isCodeFrameCopy(value: unknown): value is CodeFrameCopy {
  if (typeof value !== 'object' || value === null || !('kinds' in value))
    return false;
  const fields = [
    'copy',
    'copyLabel',
    'copying',
    'copied',
    'unavailable',
    'failed',
    'plainText',
  ] as const;
  const kinds = value.kinds;
  return (
    fields.every((field) => typeof Reflect.get(value, field) === 'string') &&
    typeof kinds === 'object' &&
    kinds !== null &&
    codeFrameKinds.every((kind) => typeof Reflect.get(kinds, kind) === 'string')
  );
}

const catalogs = new Map(
  await Promise.all(
    localeIds.map(async (locale) => {
      const module: unknown = await import(`../content/shell/${locale}.ts`);
      if (
        typeof module !== 'object' ||
        module === null ||
        !('messages' in module) ||
        typeof module.messages !== 'object' ||
        module.messages === null ||
        !('codeFrame' in module.messages) ||
        !isCodeFrameCopy(module.messages.codeFrame)
      )
        throw new Error(`Invalid documentation code catalog: ${locale}`);
      return [locale, module.messages.codeFrame] as const;
    }),
  ),
);

export function documentationCodeFrames(): StarlightPlugin {
  return {
    name: 'valado-code-frames',
    hooks: {
      'config:setup'({ absolutePathToLang, addIntegration }) {
        addIntegration({
          name: 'valado-code-frames',
          hooks: {
            'astro:config:setup'({ config, injectScript }) {
              const processor = config.markdown.processor;
              if (!isUnifiedProcessor(processor))
                throw new Error('Documentation code frames require unified');
              processor.options.remarkPlugins.push(captureCodeFrames);
              processor.options.rehypePlugins.push([
                renderCodeFrames,
                {
                  copyForFile(path: string) {
                    const language = absolutePathToLang(path);
                    if (!isLocale(language))
                      throw new Error(
                        `Unsupported documentation code language: ${language}`,
                      );
                    return catalogs.get(language)!;
                  },
                },
              ]);
              const enhancement = fileURLToPath(
                new URL('./enhance.ts', import.meta.url),
              );
              injectScript('page', `import ${JSON.stringify(enhancement)};`);
            },
          },
        });
      },
    },
  };
}

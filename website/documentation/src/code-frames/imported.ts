import type { ShikiConfig } from '@astrojs/markdown-remark';
import { buildCodeFrame } from './frame';
import type { CodeFrame, CodeFrameCopy } from './types';

type CodeTransformer = NonNullable<ShikiConfig['transformers']>[number];

export function importedCodeFrame(
  frame: CodeFrame,
  copy: CodeFrameCopy,
): CodeTransformer {
  return {
    name: 'valado-imported-code-frame',
    root(root) {
      const code = root.children.find(
        (node) => node.type === 'element' && node.tagName === 'pre',
      );
      if (!code || code.type !== 'element')
        throw new Error('Imported documentation code requires a native pre');
      root.children = [buildCodeFrame(code, frame, copy)];
    },
  };
}

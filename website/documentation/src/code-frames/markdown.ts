import type {
  Node,
  RemarkPlugin,
  RehypePlugin,
} from '@astrojs/markdown-remark';
import type { Element, Properties, Root } from 'hast';
import { buildCodeFrame } from './frame';
import { codeFrameMetadata } from './metadata';
import {
  isCodeFrameKind,
  normalizeCodePayload,
  type CodeFrameCopy,
} from './types';

type MarkdownNode = Node & {
  value?: string | undefined;
  lang?: string | null | undefined;
  meta?: string | null | undefined;
  children?: MarkdownNode[] | undefined;
  data?:
    | { hName?: string | undefined; hProperties?: Properties | undefined }
    | undefined;
};

type CodeFrameOptions = {
  copyForFile: (path: string) => CodeFrameCopy;
};

export const captureCodeFrames: RemarkPlugin = () => (tree) => {
  function walk(parent: MarkdownNode): void {
    parent.children?.forEach((node, index, children) => {
      if (node.type !== 'code' || typeof node.value !== 'string') {
        walk(node);
        return;
      }
      const metadata = codeFrameMetadata(node.meta);
      children[index] = {
        type: 'documentationCode',
        children: [node],
        data: {
          hName: 'valado-code-source',
          hProperties: {
            dataCodePayload: normalizeCodePayload(node.value),
            dataCodeLanguage: node.lang ?? '',
            dataCodeKind: metadata.kind,
            dataCodeTitle: metadata.title,
          },
        },
      };
    });
  }
  walk(tree);
};

export const renderCodeFrames: RehypePlugin<[CodeFrameOptions]> =
  ({ copyForFile }) =>
  (tree, file) => {
    const copy = copyForFile(file.path);
    function walk(parent: Root | Element): void {
      parent.children.forEach((node, index) => {
        if (node.type !== 'element') return;
        if (node.tagName !== 'valado-code-source') {
          walk(node);
          return;
        }
        const payload = node.properties['dataCodePayload'];
        const language = node.properties['dataCodeLanguage'];
        const kind = node.properties['dataCodeKind'];
        const title = node.properties['dataCodeTitle'];
        if (
          typeof payload !== 'string' ||
          typeof language !== 'string' ||
          typeof title !== 'string' ||
          !isCodeFrameKind(kind)
        )
          throw new Error('Invalid documentation code frame metadata');
        const code = node.children.find(
          (child) => child.type === 'element' && child.tagName === 'pre',
        );
        if (!code || code.type !== 'element')
          throw new Error('Documentation code frame requires a native pre');
        parent.children[index] = buildCodeFrame(
          code,
          { payload, language, kind, title },
          copy,
        );
      });
    }
    walk(tree);
  };

import type { Element, ElementContent } from 'hast';
import { codeLanguageLabel } from './metadata';
import { copyActionIcons } from './icons';
import type { CodeFrame, CodeFrameCopy } from './types';

function label(className: string, value: string): Element {
  return {
    type: 'element',
    tagName: 'span',
    properties: { className: [className] },
    children: [{ type: 'text', value }],
  };
}

export function buildCodeFrame(
  code: Element,
  frame: CodeFrame,
  copy: CodeFrameCopy,
): Element {
  const language = codeLanguageLabel(frame.language, copy.plainText);
  const visibleKind = frame.kind === 'output' || frame.kind === 'fragment';
  const details: ElementContent[] = [];
  if (frame.title)
    details.push(label('code-frame-title', frame.title), {
      type: 'text',
      value: ' ',
    });
  details.push(
    label(
      visibleKind ? 'code-frame-kind' : 'code-frame-context',
      copy.kinds[frame.kind],
    ),
    { type: 'text', value: ' ' },
    label('code-frame-context', language),
  );
  return {
    type: 'element',
    tagName: 'valado-code-frame',
    properties: {
      className: ['code-frame'],
      dataCodePayload: frame.payload,
      dataCodeCopying: copy.copying,
      dataCodeCopied: copy.copied,
      dataCodeUnavailable: copy.unavailable,
      dataCodeFailed: copy.failed,
    },
    children: [
      {
        type: 'element',
        tagName: 'div',
        properties: {
          className: [
            'code-frame-caption',
            ...(frame.title || visibleKind
              ? ['code-frame-caption-visible']
              : []),
          ],
        },
        children: details,
      },
      {
        type: 'element',
        tagName: 'span',
        properties: {
          className: ['code-frame-status'],
          dataCodeStatus: '',
          role: 'status',
          ariaLive: 'polite',
          ariaAtomic: 'true',
        },
        children: [],
      },
      {
        type: 'element',
        tagName: 'div',
        properties: { className: ['code-frame-row'] },
        children: [
          code,
          {
            type: 'element',
            tagName: 'button',
            properties: {
              type: 'button',
              hidden: true,
              dataCodeCopy: '',
              ariaLabel: copy.copyLabel,
              title: copy.copyLabel,
            },
            children: copyActionIcons(),
          },
        ],
      },
    ],
  };
}

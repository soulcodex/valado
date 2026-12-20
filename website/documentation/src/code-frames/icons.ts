import type { Element } from 'hast';

export function copyActionIcons(): Element[] {
  return [
    {
      type: 'element',
      tagName: 'svg',
      properties: {
        className: ['code-frame-copy-icon'],
        viewBox: '0 0 24 24',
        width: 20,
        height: 20,
        fill: 'none',
        stroke: 'currentColor',
        strokeWidth: '1.7',
        strokeLinecap: 'round',
        strokeLinejoin: 'round',
        ariaHidden: 'true',
        focusable: 'false',
      },
      children: [
        {
          type: 'element',
          tagName: 'rect',
          properties: { x: '8', y: '8', width: 12, height: 13, rx: '2' },
          children: [],
        },
        {
          type: 'element',
          tagName: 'path',
          properties: {
            d: 'M16 8V5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v10a2 2 0 0 0 2 2h3',
          },
          children: [],
        },
      ],
    },
    {
      type: 'element',
      tagName: 'svg',
      properties: {
        className: ['code-frame-check-icon'],
        viewBox: '0 0 24 24',
        width: 20,
        height: 20,
        fill: 'none',
        stroke: 'currentColor',
        strokeWidth: '1.7',
        strokeLinecap: 'round',
        strokeLinejoin: 'round',
        ariaHidden: 'true',
        focusable: 'false',
      },
      children: [
        {
          type: 'element',
          tagName: 'path',
          properties: { d: 'm5 12 4 4L19 6' },
          children: [],
        },
      ],
    },
  ];
}

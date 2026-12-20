import { isCodeFrameKind, type CodeFrameKind } from './types';

export function codeFrameMetadata(meta: string | null | undefined): {
  kind: CodeFrameKind;
  title: string;
} {
  let kind: CodeFrameKind = 'code';
  let title = '';
  for (const match of (meta ?? '').matchAll(
    /(?:^|\s)(kind|title)="([^"]*)"/g,
  )) {
    const value = match[2]!;
    if (match[1] === 'title') {
      title = value;
      continue;
    }
    if (!isCodeFrameKind(value))
      throw new Error(`Unknown documentation code kind: ${value}`);
    kind = value;
  }
  return { kind, title };
}

export function codeLanguageLabel(language: string, plainText: string): string {
  switch (language) {
    case '':
    case 'text':
    case 'txt':
    case 'plaintext':
      return plainText;
    case 'sh':
    case 'shell':
      return 'Shell';
    case 'bash':
      return 'Bash';
    case 'yaml':
    case 'yml':
      return 'YAML';
    case 'json':
      return 'JSON';
    case 'ts':
    case 'typescript':
      return 'TypeScript';
    case 'tsx':
      return 'TSX';
    case 'go':
      return 'Go';
    default:
      return language;
  }
}

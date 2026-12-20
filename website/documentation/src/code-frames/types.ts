export const codeFrameKinds = [
  'commands',
  'manifest',
  'fragment',
  'output',
  'code',
] as const;

export type CodeFrameKind = (typeof codeFrameKinds)[number];

export function isCodeFrameKind(value: unknown): value is CodeFrameKind {
  return codeFrameKinds.some((kind) => kind === value);
}

export type CodeFrameCopy = {
  readonly copy: string;
  readonly copyLabel: string;
  readonly copying: string;
  readonly copied: string;
  readonly unavailable: string;
  readonly failed: string;
  readonly plainText: string;
  readonly kinds: Readonly<Record<CodeFrameKind, string>>;
};

export type CodeFrame = {
  readonly payload: string;
  readonly language: string;
  readonly kind: CodeFrameKind;
  readonly title: string;
};

export function normalizeCodePayload(value: string): string {
  return value.replace(/\r\n?/g, '\n');
}

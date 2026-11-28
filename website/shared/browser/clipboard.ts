export type CopyResult =
  { readonly status: 'copied' } | { readonly status: 'unavailable' | 'failed' };
export type ClipboardPort = { write(text: string): Promise<CopyResult> };

export const browserClipboard: ClipboardPort = {
  async write(text) {
    if (!navigator.clipboard) return { status: 'unavailable' };
    try {
      await navigator.clipboard.writeText(text);
      return { status: 'copied' };
    } catch {
      return { status: 'failed' };
    }
  },
};

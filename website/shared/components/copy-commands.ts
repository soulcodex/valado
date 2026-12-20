import { browserClipboard } from '../browser/clipboard';
const feedbackDurationMs = 2200;
export function enhanceCommandCopy(root: HTMLElement, signal: AbortSignal) {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const buttons = [
    ...root.querySelectorAll<HTMLButtonElement>('[data-command]'),
  ];
  const labels = new Map(buttons.map((button) => [button, button.textContent]));
  const statuses = [...root.querySelectorAll<HTMLElement>('[role=status]')];
  const reset = () => {
    clearTimeout(timer);
    statuses.forEach((status) => {
      status.textContent = '';
    });
    labels.forEach((label, button) => {
      button.textContent = label;
    });
  };
  buttons.forEach((button) => {
    const status = button
      .closest('[data-copy-footer]')!
      .querySelector<HTMLElement>('[role=status]')!;
    button.hidden = false;
    button.addEventListener(
      'click',
      () => {
        const copy = async () => {
          reset();
          button.disabled = true;
          const result = await browserClipboard.write(
            button.dataset['command']!,
          );
          if (!root.isConnected) return;
          button.disabled = false;
          if (button.closest('[inert]')) return;
          if (result.status !== 'copied') {
            status.textContent = button.dataset['failure']!;
            return;
          }
          button.textContent = button.dataset['copied']!;
          status.textContent = button.dataset['success']!;
          timer = setTimeout(reset, feedbackDurationMs);
        };
        void copy();
      },
      { signal },
    );
  });
  signal.addEventListener('abort', reset, { once: true });
  return { reset };
}

import { browserClipboard } from '@shared/browser/clipboard';

const feedbackResetMilliseconds = 5000;

class CodeFrameElement extends HTMLElement {
  #connection = 0;
  #listeners: AbortController | undefined;
  #resetTimer: number | undefined;
  #button: HTMLButtonElement | undefined;
  #status: HTMLElement | undefined;

  connectedCallback(): void {
    if (this.#listeners) return;
    const button = this.querySelector<HTMLButtonElement>('[data-code-copy]')!;
    const status = this.querySelector<HTMLElement>('[data-code-status]')!;
    this.#button = button;
    this.#status = status;
    this.#listeners = new AbortController();
    const connection = ++this.#connection;
    button.addEventListener(
      'click',
      () => {
        void this.#copy(button, status, connection);
      },
      { signal: this.#listeners.signal },
    );
    button.hidden = false;
  }

  disconnectedCallback(): void {
    this.#connection++;
    this.#listeners?.abort();
    this.#listeners = undefined;
    window.clearTimeout(this.#resetTimer);
    this.#resetTimer = undefined;
    if (this.#button) {
      this.#button.disabled = false;
      this.#button.hidden = true;
    }
    if (this.#status) this.#status.textContent = '';
    delete this.dataset['copyState'];
  }

  async #copy(
    button: HTMLButtonElement,
    status: HTMLElement,
    connection: number,
  ): Promise<void> {
    if (button.disabled) return;
    window.clearTimeout(this.#resetTimer);
    status.textContent = this.dataset['codeCopying']!;
    const hadFocus = document.activeElement === button;
    button.disabled = true;
    this.dataset['copyState'] = 'pending';
    const result = await browserClipboard.write(this.dataset['codePayload']!);
    if (connection !== this.#connection) return;
    button.disabled = false;
    if (hadFocus && document.activeElement === document.body)
      button.focus({ preventScroll: true });
    this.dataset['copyState'] = result.status;
    const messages = {
      copied: this.dataset['codeCopied']!,
      unavailable: this.dataset['codeUnavailable']!,
      failed: this.dataset['codeFailed']!,
    };
    status.textContent = messages[result.status];
    this.#resetTimer = window.setTimeout(() => {
      status.textContent = '';
      delete this.dataset['copyState'];
      this.#resetTimer = undefined;
    }, feedbackResetMilliseconds);
  }
}

if (!customElements.get('valado-code-frame'))
  customElements.define('valado-code-frame', CodeFrameElement);

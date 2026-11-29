import { browserClipboard } from '../browser/clipboard';
const feedbackDurationMs = 2200;
class ValadoInstallation extends HTMLElement {
  #controller = new AbortController();
  #timer: ReturnType<typeof setTimeout> | undefined;
  connectedCallback() {
    const tabs = [...this.querySelectorAll<HTMLButtonElement>('[role=tab]')];
    const panels = [
      ...this.querySelectorAll<HTMLElement>('[data-install-panel]'),
    ];
    const tablist = this.querySelector<HTMLElement>('[role=tablist]');
    const status = this.querySelector<HTMLElement>('[role=status]');
    if (!tabs.length || !tablist || !status) return;
    const copyButtons = [
      ...this.querySelectorAll<HTMLButtonElement>('[data-command]'),
    ];
    const labels = new Map(
      copyButtons.map((button) => [button, button.textContent]),
    );
    const resetFeedback = () => {
      clearTimeout(this.#timer);
      status.textContent = '';
      labels.forEach((label, button) => {
        button.textContent = label;
      });
    };
    const activate = (selected: number, focus = false) => {
      resetFeedback();
      tabs.forEach((tab, index) => {
        const active = index === selected;
        tab.setAttribute('aria-selected', String(active));
        tab.tabIndex = active ? 0 : -1;
        const panel = panels[index];
        if (!panel) return;
        panel.inert = !active;
        panel.setAttribute('role', 'tabpanel');
        panel.setAttribute('aria-labelledby', tab.id);
        panel.tabIndex = active ? 0 : -1;
      });
      status.textContent = '';
      if (focus) tabs[selected]?.focus();
    };
    tabs.forEach((tab, index) => {
      tab.addEventListener('click', () => activate(index), {
        signal: this.#controller.signal,
      });
      tab.addEventListener(
        'keydown',
        (event) => {
          let selected: number;
          switch (event.key) {
            case 'ArrowRight':
              selected = (index + 1) % tabs.length;
              break;
            case 'ArrowLeft':
              selected = (index - 1 + tabs.length) % tabs.length;
              break;
            case 'Home':
              selected = 0;
              break;
            case 'End':
              selected = tabs.length - 1;
              break;
            default:
              return;
          }
          event.preventDefault();
          activate(selected, true);
        },
        { signal: this.#controller.signal },
      );
    });
    copyButtons.forEach((button) => {
      const label = button.textContent;
      button.hidden = false;
      const copy = async () => {
        resetFeedback();
        button.disabled = true;
        const result = await browserClipboard.write(
          button.dataset['command'] ?? '',
        );
        if (!this.isConnected) return;
        button.disabled = false;
        if (button.closest<HTMLElement>('[data-install-panel]')?.inert) return;
        clearTimeout(this.#timer);
        if (result.status !== 'copied') {
          status.textContent = button.dataset['failure'] ?? '';
          return;
        }
        button.textContent = button.dataset['copied'] ?? label;
        status.textContent = button.dataset['success'] ?? '';
        this.#timer = setTimeout(() => {
          button.textContent = label;
          status.textContent = '';
        }, feedbackDurationMs);
      };
      button.addEventListener(
        'click',
        () => {
          void copy();
        },
        { signal: this.#controller.signal },
      );
    });
    activate(0);
    tablist.hidden = false;
    this.setAttribute('data-enhanced', '');
  }
  disconnectedCallback() {
    this.#controller.abort();
    clearTimeout(this.#timer);
  }
}
customElements.define('valado-installation', ValadoInstallation);

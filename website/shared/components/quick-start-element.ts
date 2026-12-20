import { defaultAnalysisAdapter } from '../installation';
import { enhanceTabGroup } from './tab-group';
import { connectAdapterSelection } from './onboarding-selection';
import { enhanceCommandCopy } from './copy-commands';

class ValadoQuickStart extends HTMLElement {
  #controller = new AbortController();
  connectedCallback() {
    const { signal } = this.#controller;
    const copy = enhanceCommandCopy(this, signal);
    const language = enhanceTabGroup({
      root: this.querySelector<HTMLElement>('[data-language-group]')!,
      signal,
      initial: defaultAnalysisAdapter,
      onSelect: (value) => {
        publish(value);
      },
    });
    const publish = connectAdapterSelection(this, signal, (adapter) => {
      language.select(adapter);
      copy.reset();
    });
  }
  disconnectedCallback() {
    this.#controller.abort();
  }
}
customElements.define('valado-quick-start', ValadoQuickStart);

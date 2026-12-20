import {
  defaultAnalysisAdapter,
  defaultInstallationMethod,
} from '../installation';
import { enhanceTabGroup } from './tab-group';
import { connectAdapterSelection } from './onboarding-selection';
import { enhanceCommandCopy } from './copy-commands';

class ValadoInstallation extends HTMLElement {
  #controller = new AbortController();
  connectedCallback() {
    const { signal } = this.#controller;
    const copy = enhanceCommandCopy(this, signal);
    const methods: ReturnType<typeof enhanceTabGroup>[] = [];
    this.querySelectorAll<HTMLElement>('[data-method-group]').forEach(
      (root) => {
        methods.push(
          enhanceTabGroup({
            root,
            signal,
            initial: defaultInstallationMethod,
            onSelect: (value) => {
              methods.forEach((group) => group.select(value));
              copy.reset();
            },
          }),
        );
      },
    );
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
customElements.define('valado-installation', ValadoInstallation);

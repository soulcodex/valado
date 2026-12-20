class ValadoHeader extends HTMLElement {
  #controller = new AbortController();
  connectedCallback() {
    const menu = this.querySelector<HTMLButtonElement>('.menu-toggle');
    const nav = this.querySelector<HTMLElement>('nav');
    const language = this.querySelector<HTMLDetailsElement>('details');
    if (!menu || !nav) return;
    this.dataset['enhanced'] = '';
    menu.hidden = false;
    const close = (focus = false) => {
      menu.setAttribute('aria-expanded', 'false');
      menu.setAttribute('aria-label', menu.dataset['open'] ?? '');
      nav.classList.remove('nav-open');
      if (focus) menu.focus();
    };
    const options = { signal: this.#controller.signal };
    menu.addEventListener(
      'click',
      () => {
        const open = menu.getAttribute('aria-expanded') !== 'true';
        menu.setAttribute('aria-expanded', String(open));
        menu.setAttribute(
          'aria-label',
          (open ? menu.dataset['close'] : menu.dataset['open']) ?? '',
        );
        nav.classList.toggle('nav-open', open);
        if (language) language.open = false;
      },
      options,
    );
    document.addEventListener(
      'keydown',
      (event) => {
        if (event.key !== 'Escape') return;
        if (menu.getAttribute('aria-expanded') === 'true') close(true);
        if (language?.open) {
          language.open = false;
          language.querySelector('summary')?.focus();
        }
      },
      options,
    );
    nav.addEventListener(
      'click',
      (event) => {
        if (!(event.target instanceof Element)) return;
        const link = event.target.closest('a');
        if (!link) return;
        close();
        if (link.hash)
          document
            .getElementById(link.hash.slice(1))
            ?.focus({ preventScroll: true });
      },
      options,
    );
    for (const link of this.querySelectorAll<HTMLAnchorElement>(
      '[data-locale-link]',
    )) {
      link.addEventListener(
        'click',
        () => {
          link.hash = window.location.hash;
        },
        options,
      );
    }
    document.addEventListener(
      'click',
      (event) => {
        if (event.target instanceof Node && !this.contains(event.target)) {
          close();
          if (language) language.open = false;
        }
      },
      options,
    );
  }
  disconnectedCallback() {
    this.#controller.abort();
  }
}
customElements.define('valado-header', ValadoHeader);

const timing = { stepDurationMs: 3000 } as const;
const firstPosition = 0;
type PlaybackState =
  | { readonly kind: 'idle' }
  | { readonly kind: 'playing'; readonly deadlineMs: number }
  | { readonly kind: 'paused'; readonly remainingMs: number };
type PlaybackLabel = 'replayLabel' | 'pauseLabel' | 'resumeLabel' | 'nextLabel';

export class BoundaryPlaybackElement extends HTMLElement {
  #events = new AbortController();
  #observer: IntersectionObserver | undefined;
  #media: MediaQueryList | undefined;
  #timer: number | undefined;
  #state: PlaybackState = { kind: 'idle' };
  #inputs: HTMLInputElement[] = [];
  #button: HTMLButtonElement | null = null;
  #label: HTMLElement | null = null;
  #position = firstPosition;

  connectedCallback(): void {
    this.#events = new AbortController();
    this.#inputs = [
      ...this.querySelectorAll<HTMLInputElement>('input[type="radio"]'),
    ];
    this.#button = this.querySelector<HTMLButtonElement>('[data-replay]');
    this.#label = this.querySelector<HTMLElement>('[data-playback-label]');
    this.#position = this.#inputs.findIndex((input) => input.checked);
    this.#media = window.matchMedia('(prefers-reduced-motion: reduce)');
    for (const [position, input] of this.#inputs.entries()) {
      input.addEventListener(
        'change',
        () => {
          this.#idle();
          this.#select(position);
        },
        { signal: this.#events.signal },
      );
    }
    this.#button?.addEventListener('click', () => this.#toggle(), {
      signal: this.#events.signal,
    });
    this.#media.addEventListener('change', () => this.#idle(), {
      signal: this.#events.signal,
    });
    document.addEventListener(
      'visibilitychange',
      () => {
        if (document.hidden) this.#pause();
      },
      { signal: this.#events.signal },
    );
    this.#observer = new IntersectionObserver(([entry]) => {
      if (!entry?.isIntersecting) this.#pause();
    });
    this.#observer.observe(this);
    this.toggleAttribute('data-enhanced', true);
    this.#idle();
  }

  disconnectedCallback(): void {
    this.#idle();
    this.#events.abort();
    this.#observer?.disconnect();
    this.removeAttribute('data-enhanced');
  }

  #select(position: number): void {
    const input = this.#inputs[position];
    if (!input) return;
    input.checked = true;
    this.#position = position;
    this.dataset['revision'] = input.value;
  }

  #setLabel(key: PlaybackLabel): void {
    if (this.#label && this.#button) {
      this.#label.textContent = this.#button.dataset[key] ?? null;
    }
  }

  #idle(): void {
    window.clearTimeout(this.#timer);
    this.#state = { kind: 'idle' };
    this.dataset['playing'] = 'false';
    this.#setLabel(this.#media?.matches ? 'nextLabel' : 'replayLabel');
  }

  #pause(): void {
    if (this.#state.kind !== 'playing') return;
    window.clearTimeout(this.#timer);
    this.#state = {
      kind: 'paused',
      remainingMs: Math.max(0, this.#state.deadlineMs - performance.now()),
    };
    this.dataset['playing'] = 'false';
    this.#setLabel('resumeLabel');
  }

  #schedule(durationMs: number): void {
    this.#state = {
      kind: 'playing',
      deadlineMs: performance.now() + durationMs,
    };
    this.dataset['playing'] = 'true';
    this.#setLabel('pauseLabel');
    this.#timer = window.setTimeout(() => {
      const next = this.#position + 1;
      if (next === this.#inputs.length) {
        this.#idle();
        return;
      }
      this.#select(next);
      this.#schedule(timing.stepDurationMs);
    }, durationMs);
  }

  #toggle(): void {
    if (this.#media?.matches) {
      this.#select((this.#position + 1) % this.#inputs.length);
      return;
    }
    switch (this.#state.kind) {
      case 'playing':
        this.#pause();
        return;
      case 'paused':
        this.#schedule(this.#state.remainingMs);
        return;
      case 'idle':
        this.#select(firstPosition);
        this.#schedule(timing.stepDurationMs);
    }
  }
}

type TabGroupOptions = {
  readonly root: HTMLElement;
  readonly initial: string;
  readonly signal: AbortSignal;
  readonly onSelect: (value: string) => void;
};
export function enhanceTabGroup({
  root,
  initial,
  signal,
  onSelect,
}: TabGroupOptions) {
  const tabs = [
    ...root.querySelectorAll<HTMLButtonElement>(
      ':scope > [role=tablist] > [role=tab]',
    ),
  ].filter((tab) => !tab.disabled);
  const panels = [
    ...root.querySelectorAll<HTMLElement>(':scope > [data-tab-panel]'),
  ];
  const tablist = root.querySelector<HTMLElement>(':scope > [role=tablist]')!;
  const select = (value: string) => {
    tabs.forEach((tab) => {
      const active = tab.dataset['tabValue'] === value;
      tab.setAttribute('aria-selected', String(active));
      tab.tabIndex = active ? 0 : -1;
    });
    panels.forEach((panel) => {
      panel.inert = panel.dataset['tabPanel'] !== value;
      panel.setAttribute('role', 'tabpanel');
      panel.tabIndex = panel.inert ? -1 : 0;
    });
  };
  const activate = (tab: HTMLButtonElement) => {
    const value = tab.dataset['tabValue']!;
    select(value);
    onSelect(value);
  };
  tabs.forEach((tab, index) => {
    tab.addEventListener('click', () => activate(tab), { signal });
    tab.addEventListener(
      'keydown',
      (event) => {
        const destinations: Readonly<Record<string, number>> = {
          ArrowRight: (index + 1) % tabs.length,
          ArrowLeft: (index - 1 + tabs.length) % tabs.length,
          Home: 0,
          End: tabs.length - 1,
        };
        const destination = destinations[event.key];
        if (destination === undefined) return;
        event.preventDefault();
        const selected = tabs[destination]!;
        activate(selected);
        selected.focus();
      },
      { signal },
    );
  });
  select(initial);
  root.setAttribute('data-enhanced', '');
  tablist.hidden = false;
  return { select };
}

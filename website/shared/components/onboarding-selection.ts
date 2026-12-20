import { isAnalysisAdapter, type AnalysisAdapterId } from '../installation';
const adapterSelectionEvent = 'valado:adapter-selection';
export function connectAdapterSelection(
  element: HTMLElement,
  signal: AbortSignal,
  select: (adapter: AnalysisAdapterId) => void,
) {
  const scope = element.closest('main')!;
  scope.addEventListener(
    adapterSelectionEvent,
    (event) => {
      if (!(event instanceof CustomEvent)) return;
      const adapter: unknown = event.detail;
      if (isAnalysisAdapter(adapter)) select(adapter);
    },
    { signal },
  );
  return (adapter: string) => {
    if (!isAnalysisAdapter(adapter)) return;
    scope.dispatchEvent(
      new CustomEvent(adapterSelectionEvent, { detail: adapter }),
    );
  };
}

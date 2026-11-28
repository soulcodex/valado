export function coordinatePlayback(
  root: HTMLElement,
  signal: AbortSignal,
): void {
  root.addEventListener(
    'play',
    (event) => {
      if (!(event.target instanceof HTMLVideoElement)) return;
      for (const video of root.querySelectorAll('video')) {
        if (video !== event.target) video.pause();
      }
    },
    { capture: true, signal },
  );
}

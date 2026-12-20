const scrollThresholdPx = 650;
const revealTiming = {
  duration: 600,
  easing: 'cubic-bezier(.2,.7,.25,1)',
} as const;

export function connectStoryNavigation(
  root: HTMLElement,
  signal: AbortSignal,
): () => void {
  const top = root.querySelector<HTMLAnchorElement>('.back-top');
  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)');
  let frame = 0;
  const update = () => {
    const height = document.documentElement.scrollHeight - window.innerHeight;
    document.documentElement.style.setProperty(
      '--page-progress',
      `${height > 0 ? (window.scrollY / height) * 100 : 0}%`,
    );
    if (top) top.hidden = window.scrollY <= scrollThresholdPx;
    frame = 0;
  };
  const schedule = () => {
    if (!frame) frame = requestAnimationFrame(update);
  };
  window.addEventListener('scroll', schedule, { passive: true, signal });
  window.addEventListener('resize', schedule, { signal });
  update();
  const links = root.querySelectorAll<HTMLAnchorElement>('[data-chapter-link]');
  const visible = new Map<string, boolean>();
  const chapters = new IntersectionObserver(
    (entries) => {
      for (const entry of entries)
        visible.set(entry.target.id, entry.isIntersecting);
      const active = [...links].find((link) =>
        visible.get(link.dataset['chapterLink'] ?? ''),
      );
      for (const link of links) {
        if (link === active) link.setAttribute('aria-current', 'step');
        else link.removeAttribute('aria-current');
      }
    },
    { rootMargin: '-15% 0px -45% 0px' },
  );
  for (const chapter of root.querySelectorAll('[data-chapter]'))
    chapters.observe(chapter);
  const reveals = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue;
        if (!reduced.matches && entry.boundingClientRect.top > 0) {
          entry.target.animate(
            [
              { opacity: 0.85, transform: 'translateY(12px)' },
              { opacity: 1, transform: 'translateY(0)' },
            ],
            revealTiming,
          );
        }
        reveals.unobserve(entry.target);
      }
    },
    { threshold: 0.08 },
  );
  for (const section of root.querySelectorAll('[data-reveal]'))
    reveals.observe(section);
  reduced.addEventListener(
    'change',
    () => {
      if (reduced.matches)
        for (const animation of root.getAnimations({ subtree: true }))
          animation.cancel();
    },
    { signal },
  );
  return () => {
    cancelAnimationFrame(frame);
    chapters.disconnect();
    reveals.disconnect();
  };
}

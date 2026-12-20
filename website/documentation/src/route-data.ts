import { defineRouteMiddleware } from '@astrojs/starlight/route-data';
import { brand } from '@shared/assets/brand';
import { project, deployment } from '@shared/site';
import { isLocale } from '@shared/i18n/locales';

export const onRequest = defineRouteMiddleware(({ locals }) => {
  const route = locals.starlightRoute;
  if (route.isFallback)
    throw new Error(`Missing translation: ${route.lang}/${route.entry.id}`);
  if (!isLocale(route.lang))
    throw new Error(`Unregistered documentation language: ${route.lang}`);
  route.head = route.head.filter(
    (entry) =>
      !(
        entry.tag === 'link' &&
        (entry.attrs?.['rel'] === 'icon' ||
          entry.attrs?.['rel'] === 'shortcut icon')
      ),
  );
  route.head.push({
    tag: 'link',
    attrs: { rel: 'icon', type: 'image/webp', href: brand.mascot.src },
  });
  route.head.push({
    tag: 'meta',
    attrs: {
      property: 'og:image',
      content: new URL(brand.mascot.src, project.documentation).href,
    },
  });
  if (
    !deployment.indexable ||
    import.meta.env.DEV ||
    route.entry.id.endsWith('404')
  ) {
    route.head.push({
      tag: 'meta',
      attrs: { name: 'robots', content: 'noindex, nofollow' },
    });
  }
  if (route.entry.id === '404') {
    route.entry = {
      ...route.entry,
      data: { ...route.entry.data, draft: false },
    };
    route.head = route.head.filter(
      (entry) =>
        !(
          entry.tag === 'link' &&
          (entry.attrs?.['rel'] === 'canonical' ||
            entry.attrs?.['rel'] === 'alternate')
        ),
    );
  }
});

import type { APIRoute } from 'astro';
import { deployment } from '@shared/site';

export const GET: APIRoute = ({ site }) =>
  new Response(
    deployment.indexable
      ? `User-agent: *\nAllow: /\nSitemap: ${new URL('sitemap-index.xml', site).href}\n`
      : 'User-agent: *\nDisallow: /\n',
    { headers: { 'Content-Type': 'text/plain; charset=utf-8' } },
  );

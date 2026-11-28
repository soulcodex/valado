import { project, deployment } from '@shared/site';
export function GET(): Response {
  return new Response(
    deployment.indexable
      ? `User-agent: *\nAllow: /\nSitemap: ${project.documentation}/sitemap-index.xml\n`
      : 'User-agent: *\nDisallow: /\n',
    { headers: { 'Content-Type': 'text/plain; charset=utf-8' } },
  );
}

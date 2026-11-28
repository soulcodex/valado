import { project } from '@shared/site';
export function GET(): Response {
  return new Response(
    `User-agent: *\nAllow: /\nSitemap: ${project.documentation}/sitemap-index.xml\n`,
    { headers: { 'Content-Type': 'text/plain; charset=utf-8' } },
  );
}

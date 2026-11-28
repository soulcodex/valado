import type { APIRoute } from 'astro';
import schema from '@schemas/valado.schema.json?raw';
export const GET: APIRoute = () =>
  new Response(schema, {
    headers: { 'Content-Type': 'application/schema+json; charset=utf-8' },
  });

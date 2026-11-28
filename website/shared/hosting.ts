import { writeFile } from 'node:fs/promises';
import type { AstroIntegration } from 'astro';
import { deployment } from './site';

export function deploymentHeaders(): AstroIntegration {
  return {
    name: 'valado-deployment-headers',
    hooks: {
      'astro:build:done': async ({ dir }) => {
        await writeFile(new URL('_headers', dir), deployment.headers);
      },
    },
  };
}

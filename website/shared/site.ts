import { env } from 'node:process';

const environments = {
  development: {
    origins: {
      marketing: 'http://127.0.0.1:4321',
      documentation: 'http://127.0.0.1:4331',
    },
    indexable: false,
  },
  local: {
    origins: {
      marketing: 'http://127.0.0.1:4322',
      documentation: 'http://127.0.0.1:4332',
    },
    indexable: false,
  },
  production: {
    origins: {
      marketing: 'https://valado.soulcodex.link',
      documentation: 'https://docs.valado.soulcodex.link',
    },
    indexable: true,
  },
  staging: {
    origins: {
      marketing: 'https://valado-public-staging.robertojosegn55.workers.dev',
      documentation:
        'https://valado-documentation-staging.robertojosegn55.workers.dev',
    },
    indexable: false,
  },
} as const;
type DeploymentTarget = keyof typeof environments;
const defaultDeploymentTarget: DeploymentTarget = 'local';
const deploymentTargetVariable = 'WEBSITE_DEPLOYMENT_TARGET';

function isDeploymentTarget(value: string): value is DeploymentTarget {
  return Object.hasOwn(environments, value);
}

const target = env[deploymentTargetVariable] ?? defaultDeploymentTarget;
if (!isDeploymentTarget(target))
  throw new Error(`Unsupported website deployment target: ${target}`);
const configuration = environments[target];

export const deployment = {
  target,
  indexable: configuration.indexable,
  headers: configuration.indexable
    ? ''
    : '/*\n  X-Robots-Tag: noindex, nofollow\n',
} as const;

export const project = {
  name: 'Valado',
  owner: 'soulcodex',
  repository: 'https://github.com/soulcodex/valado',
  ...configuration.origins,
} as const;

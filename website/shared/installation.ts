export const installationMethods = [
  {
    id: 'curl',
    label: 'cURL + Bash',
    command:
      'curl -fsSL https://raw.githubusercontent.com/soulcodex/valado/v0.1.0/install.sh | bash', // x-release-please-version
  },
  {
    id: 'homebrew',
    label: 'Homebrew',
    command: 'brew install soulcodex/tap/valado',
  },
] as const;

export type InstallationMethodId = (typeof installationMethods)[number]['id'];
export type InstallationCopy = {
  readonly methodsLabel: string;
  readonly methods: Readonly<Record<InstallationMethodId, string>>;
  readonly instruction: string;
  readonly copy: string;
  readonly copied: string;
  readonly success: string;
  readonly failure: string;
};

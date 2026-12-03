export const analysisAdapters = [
  { id: 'go', label: 'Go', formula: 'soulcodex/tap/valado' },
  {
    id: 'typescript',
    label: 'TypeScript',
    formula: 'soulcodex/tap/valado-typescript',
  },
] as const;
export type AnalysisAdapterId = (typeof analysisAdapters)[number]['id'];
export const defaultAnalysisAdapter = analysisAdapters[0].id;
export const onboardingLanguages = [
  ...analysisAdapters.map(({ id, label }) => ({
    id,
    label,
    status: 'available' as const,
  })),
  { id: 'python', label: 'Python', status: 'coming-soon' },
] as const;
export type OnboardingLanguageId = (typeof onboardingLanguages)[number]['id'];
export function isAnalysisAdapter(value: unknown): value is AnalysisAdapterId {
  return analysisAdapters.some((adapter) => adapter.id === value);
}

export const installationMethods = [
  { id: 'curl', label: 'cURL + Bash' },
  { id: 'homebrew', label: 'Homebrew' },
] as const;
export type InstallationMethodId = (typeof installationMethods)[number]['id'];
export const defaultInstallationMethod = installationMethods[0].id;
const installerRelease = 'v0.1.0'; // x-release-please-version
const installerUrl = `https://raw.githubusercontent.com/soulcodex/valado/${installerRelease}/install.sh`;
const recipes: Readonly<
  Record<
    InstallationMethodId,
    (adapter: (typeof analysisAdapters)[number]) => string
  >
> = {
  curl: (adapter) => {
    const selection =
      adapter.id === 'typescript' ? ' --adapter typescript' : '';
    return `curl -fsSL ${installerUrl} | bash -s -- --version ${installerRelease}${selection}`;
  },
  homebrew: (adapter) => `brew install ${adapter.formula}`,
};
export function installationCommand(
  adapterId: AnalysisAdapterId,
  method: InstallationMethodId,
): string {
  const adapter = analysisAdapters.find((entry) => entry.id === adapterId)!;
  return recipes[method](adapter);
}

export type InstallationCopy = {
  readonly languagesLabel: string;
  readonly comingSoon: string;
  readonly adapters: Readonly<Record<AnalysisAdapterId, string>>;
  readonly methodsLabel: string;
  readonly methods: Readonly<Record<InstallationMethodId, string>>;
  readonly instruction: string;
  readonly copy: string;
  readonly copied: string;
  readonly success: string;
  readonly failure: string;
};
export type QuickStartCopy = {
  readonly languagesLabel: string;
  readonly comingSoon: string;
  readonly terminal: string;
  readonly after: string;
  readonly policyStep: string;
  readonly outcome: string;
  readonly commandsLabel: string;
  readonly copy: string;
  readonly copied: string;
  readonly success: string;
  readonly failure: string;
};
export function quickStartCommands(
  adapter: AnalysisAdapterId,
  policyStep: string,
): string {
  return [
    `valado init . --adapter ${adapter}`,
    `# ${policyStep}`,
    'valado config check .',
    'valado check .',
  ].join('\n');
}

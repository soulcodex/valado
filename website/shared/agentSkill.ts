export const agentSkill = {
  name: 'valado-policy',
  installCommand:
    'npx skills add soulcodex/valado@v0.1.0 --skill valado-policy', // x-release-please-version
} as const;

export type AgentSkillCommandCopy = {
  readonly optional: string;
  readonly instruction: string;
  readonly copy: string;
  readonly success: string;
  readonly failure: string;
};

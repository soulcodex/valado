# Change workflow resource

Use this resource with the language-independent guidance in `SKILL.md`. It explains how to work
inside Valado's advisory model when a task changes source or policy. Exact guard flags, result
fields, receipts and provider settings belong to the installed release and the repository's own
documentation. This page teaches decisions, not another command contract.

Valado reports evidence about a complete comparison of an approved base and a candidate. It does not
enforce policy, approve architecture, query provider approvals, advance a baseline or modify source.
Repository protection and independent owners supply enforcement and authorization.

## Classify from complete facts

Read the complete cumulative change from the approved base to the candidate, including all commits,
paths and both sides of a rename. Do not classify from a PR or MR title, label, commit message, or a
statement of intent.

- **Ordinary implementation.** Policy meaning and reached checking controls are unchanged. Tests,
  documents and ordinary source may change. The full check still decides whether the result passes.
- **Policy-only proposal.** Only the configured policy path changes, and the change has semantic
  meaning. Put the rationale in the PR or MR description, not in another changed file.
- **Mixed change.** A semantic policy change plus any other changed path never passes. That includes
  tests, documents, checking controls, and either side of a rename. Splitting the edits across
  commits in one PR does not alter the cumulative decision.
- **Control change.** Policy meaning is unchanged but a reached checking tool, invocation, workflow
  or ownership control changed. Treat it as governance work, not ordinary implementation.
- **Unknown.** If required source, context, identity, control or analysis facts are not established,
  the result is incomplete and cannot authorize readiness.

A policy-only proposal starts from the approved target, not a branch that already carries
implementation work. Moving the policy edit to a later commit does not split the PR.

## Repair first, then stop and propose

1. Run the check against the exact revision or index you intend to submit.
2. Repair the implementation to satisfy the approved policy. Do not weaken or delete a rule, widen
   an allow list, add an exception, disable a control or edit the baseline to obtain a pass.
3. If the requested design cannot satisfy the approved architecture, stop and report the conflict.
   Do not choose a new architecture silently.
4. If a policy change is genuinely intended, separate it into its own proposal with rationale. It
   needs independent owner authorization before adoption. Submitting it does not approve it.
5. If neither the code nor the policy can safely go first, propose a finite transition for review
   instead of retrying or forcing a pass.

There is no force, approved, intent or migration flag that waives mixed-change rejection. No command
automatically updates the approved baseline after adoption.

## Worked outcomes

### Ordinary implementation

A feature adds a handler, tests and a guide while the policy file is unchanged. The result is
ordinary implementation, and the full check determines pass or violation. This does not authorize a
new architectural dependency or guarantee provider review coverage.

### Policy-only proposal

A proposal adds one allow target and changes only the configured policy path. The description
carries the rationale. Its technical result reports the semantic difference, the complete
current-code impact and whether independent review is required. A final pair that passes can be
technically ready while approval is still pending. A green result is not approval.

If the proposed rule conflicts with current code, a complete failing impact may still be reviewable
for discussion, but it cannot activate on a protected target until the code and policy pass
together. Missing analysis or invalid policy is not a reviewable proposal shortcut.

### Rejected evasion

A branch adds a forbidden dependency and weakens the policy so the final pair passes. Another branch
splits the policy and source edits across commits, or adds the rationale as an extra file. Both
remain mixed changes in that cumulative PR and are rejected. Labels, intent text, or human approval
of one part do not convert it into ordinary work.

Genuinely separate policy-only and code-only PRs starting from independently adopted baselines can
have their documented classifications, but two PRs alone do not split a cumulative mixed change or
prove independent approval.

### Finite transition

When a code move and a policy change cannot safely land together, a reviewed sequence can be:

1. a policy-only bridge that recognizes both exact old and new paths.
2. a code-only move to the new path.
3. a policy-only tightening that removes the old selector.

Each adopted state must pass on its own and needs the same independent authorization. Do not add a
broad wildcard allowance or an atomic mixed exception. If no safe bounded sequence exists, the next
action is an owner decision.

## Readiness, approval and controls

- Local submission feedback is early evidence, not remote approval and not a tamper-proof mandatory
  control.
- A technically ready result is not independent approval, merge permission or proof that the
  architecture is good design.
- The repository owner controls protected target branches, mandatory trusted invocation, required
  complete checks, validation bound to the current candidate and context, policy and control-file
  ownership, approval freshness and dismissal, identity and credential separation, and explicit
  authorized bypass actors.
- Agent credentials must not grant policy approval or a protection bypass. Two separate PRs do not
  confer authority.
- Provider review rules may require owner review for harmless policy formatting even when the
  semantic classification is ordinary. That is a provider rule, not a Valado finding.
- A trusted Action or snippet cannot force its own invocation, and no local result proves real
  event execution, human approval or merge blocking.

## Report honestly

State the exact command and result you observed, including exit status, the analyzed scope, and any
incomplete reasons. Say whether the cumulative change is ordinary, policy-only, mixed, a control
change, or unknown. Do not claim approval, merge, provider enforcement, or a check you did not run.
Treat examples here as conceptual guidance, not as executed proof about the developer's repository.

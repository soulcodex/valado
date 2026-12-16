# Website product contract

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Developers who declare architectural boundaries and use coding agents to change a codebase.
They need to keep architectural decisions explicit while an agent implements a working change.
They review implementation changes and changes to the architectural policy as separate decisions.

## Product Purpose

Valado turns developer-declared architectural boundaries into deterministic dependency checks.
The developer owns the policy. A coding agent changes source. Valado independently reports findings.
Repository settings determine enforcement.

The public website explains the value. Documentation gives exact tasks, expected outcomes, limits,
and the reason behind each choice. Keep it concise. Separate concepts, task guides, adapter support,
and exact reference. Omit implementation details that do not help consumers use Valado. Use
executable examples verified against the current source.

## Positioning

The policy core is language-independent. Language adapters supply source units and dependency
evidence through a common architectural model. Readers should be able to describe architecture
independently of implementation and map that intent to each codebase. Concrete paths, import
identifiers, build contexts, and adapter capabilities need explicit mapping.

Standalone policy, structured findings and semantic policy comparisons make architectural decisions
visible in agent-assisted development. Use Valado alongside architecture tests. Its dependency model
does not replace tests for behavior or constraints outside that model.

## Operating Context

Developers maintain policy with their source code and use the CLI to validate policy, inspect
dependency findings and compare policy changes. Coding agents use those findings to repair code.
Agent instructions communicate intent. Local Git hooks provide early feedback. Required CI checks
on protected branches can enforce the workflow when no applicable bypass permits skipping them.

Marketing and public documentation are separate web applications with shared identity, onboarding
and localization contracts. Public product documentation belongs to `website/documentation/`.
This folder contains internal guidance for both websites.

## Capabilities and Constraints

Explain the policy and adapter model in concepts and introductions. Put exact language
inputs, evidence and limits in the owning adapter reference. Avoid repeated release-status
narration such as "only adapter", "currently shipped" or "available today". Do not imply that
an undocumented adapter exists or imply support beyond the agreed adapter contract.

Valado reports findings. It does not choose the architecture, change source code or block a merge
by itself. Keep policy evaluation distinct from source analysis and repository enforcement.

## Analysis and distribution

Core includes Go. TypeScript is an optional external adapter. Official Homebrew packages discover
the adapter through their own installation context without user registration. Analysis commands
select the adapter for each invocation with `--adapter`, defaulting to Go. Init creates a generic
starter without selecting or checking an adapter. Analysis settings select evidence. The
language-independent policy engine evaluates declared permissions and does not infer compiler
settings.

Go is first and selected by default in shared onboarding. Both sites offer language icons and the
same cURL + Bash/Homebrew recipes. Consume the existing release-version and command owners.
No separate Go package, adapter-free binary or automatic installation is implied.

## Brand Commitments

Keep the Valado name, its Galician origin and the canonical mascot, wordmark and approved facial
animation. Preserve the established visual identity as specified in [Design](DESIGN.md).
Use direct, precise language and full stops to separate ideas. Avoid verbose explanations and
internal details that do not help the reader act.

English owns the visual composition. Other languages use the same components, typography and
layout. Adapt wording without losing meaning. Documentation prioritizes reading, search and
navigation. Surface-specific strategy belongs in the application development guides.

## Evidence on Hand

- [Canonical artwork](../shared/assets/) includes the mascot, wordmark and facial assets.
- Four approved [45-second story videos](../public/static/videos/) illustrate the architectural
  workflow. Preserve English footage and provide localized summaries.
- [Public documentation](../documentation/src/content/docs/) contains task guides, concepts,
  adapter references and CLI/policy references backed by the product contract.
- The [normative policy schema](../../schemas/valado.schema.json) owns manifest structure.
  Use the relevant implementation contract to establish runtime behavior.

Use actual source revisions and execution receipts when validating claims. A rendered website,
recorded story or successful website build does not prove that a CLI command or installer works.

## Product Principles

1. Keep the developer in control of architectural decisions. The agent implements. Valado checks.
2. Separate architectural intent from language-specific evidence and implementation details.
3. Give people and agents precise findings and make policy changes visible alongside code review.
4. Explain the lasting model concisely and document exact tasks and limits where readers need them.
5. Ground capability claims and examples in the owning source and actual validation evidence.

## Accessibility & Inclusion

Keep essential reading, navigation and native media usable without JavaScript. Support keyboard
navigation, visible focus, semantic HTML and reduced motion. Provide readable mobile layouts and
accessible controls without covering the mascot's face.

Every registered language must preserve technical meaning and fit the English composition. Review
translations for natural language as well as accuracy. Keep code, flags, paths and identifiers
literal. Localize metadata, controls and accessibility text as well as visible prose.

## Durable content

Describe the agreed final product in the present tense. Keep product sequencing, dated approval
notes, deferred checks and deployment receipts in external execution evidence, not this guide or
customer-facing Markdown. Runtime verification and website validation are different evidence.
Do not fabricate either to support the copy.

# Website product contract

Valado turns developer-declared architectural boundaries into deterministic dependency checks.
The developer owns the policy. A coding agent changes source. Valado independently reports findings.
Repository settings determine enforcement.

The policy core is language-independent. Language adapters supply source units and dependency
evidence through a common architectural model. Readers should be able to describe architecture
independently of implementation and map that intent to each codebase. Concrete paths, import
identifiers, build contexts, and adapter capabilities need explicit mapping.

Explain that lasting model in concepts and introductions. Put exact language inputs, evidence and
limits in the owning adapter reference. Avoid repeated release-status narration such as "only
adapter", "currently shipped" or "available today". Do not imply that an undocumented adapter exists
or imply support beyond the agreed adapter contract.

The public website explains the value. Documentation gives exact tasks, expected outcomes, limits,
and the reason behind each choice. Keep it concise. Separate concepts, task guides, adapter support,
and exact reference. Omit implementation details that do not help consumers use Valado. Use
executable examples verified against the current source.

English owns the visual composition. Other languages use the same components, typography, and
layout. Adapt wording without losing meaning. Keep canonical artwork, cream/brown/green surfaces,
sticker borders, and the approved mascot. Documentation prioritizes reading, search, and navigation.

Public product content belongs to `website/documentation/`. This folder is internal website
guidance.

## Analysis and distribution

Core includes Go. TypeScript is an optional external adapter. Official Homebrew packages discover
the adapter through their own installation context without user registration. Each policy selects
one adapter through `analysis.adapter`. Init requires an explicit available adapter and checks its
readiness before writing. Analysis settings select evidence. The language-independent policy engine
evaluates declared permissions and does not infer compiler settings.

Go is first and selected by default in shared onboarding. Both sites offer language icons and the
same cURL + Bash/Homebrew recipes. Consume the existing release-version and command owners.
No separate Go package, adapter-free binary or automatic installation is implied.

## Durable content

Describe the agreed final product in the present tense. Keep product sequencing, dated approval
notes, deferred checks and deployment receipts in external execution evidence, not this guide or
customer-facing Markdown. Runtime verification and website validation are different evidence.
Do not fabricate either to support the copy.

# Website copy and localization

Read before changing public copy, examples, translated content or localized composition. Apply the
[mandatory design gate](DESIGN.md#mandatory-change-gate) and
[locale architecture](ARCHITECTURE.md#localization).

## Layout contract for every language

The approved English layout is the fixed composition for every locale. Preserve component widths,
typography, spacing, artwork, and responsive structure. Translate into the existing content slots.
Do not add language-specific CSS, smaller type, or different grid/mascot arrangements to make a
translation fit. On desktop, the hero has one line for the agent action and one green line for the
architectural outcome. Keep those two message units independently editable in each catalog.

Adapt wording for natural, concise language while retaining the same intent, technical conditions,
and actor roles. Review headline line counts, label wrapping, button size, paragraph measure, and
sticker/face clearance against the English composition at the same viewport. A translation that
breaks these bounds needs editorial revision before acceptance. Do not truncate text or remove a
qualification to pass. If equivalent wording cannot fit, bring the concrete copy decision to the
developer instead of introducing a special layout for that language.

## Copy meaning and editorial review

Review changed public copy twice, in every affected locale: first for factual and semantic
correctness, then for clarity and natural language. This includes headings, body text, CTAs,
examples, image alternatives, control labels, notices, metadata, and social previews. Record the
authoritative source and revision for technical claims. Recheck the final rendered result after
corrections.

The semantic pass checks who acts, what is checked, scope, conditions, and expected outcome.
Preserve distinctions between policy validation and dependency analysis, code repair and policy
relaxation, an advisory finding and repository enforcement, a language-independent policy core
and an implemented adapter, and a simulation/recorded illustration and live CLI execution.
Installation, schema, commands, result/exit semantics, and support claims need actual product or
release evidence. Do not imply that Valado edits code, infers architecture, or independently
prevents every merge. Keep important limitations readable beside the relevant claim.

Documentation explains durable concepts and contracts. Describe architectural intent, the shared
policy model and each adapter's responsibility. Put concrete language inputs and limits in the
owning adapter reference. Avoid repeating temporary adapter counts or release-status wording in
introductions and concepts. Exact commands and support claims require implementation evidence before
public onboarding. Describe the agreed product contract rather than its rollout stages. Keep
deferred checks in external execution evidence. A website build does not execute documented
commands.

Write for consumers. Explain what to do, why a decision matters and what result to expect.
Keep setup guides short. Put task-relevant limits in the owning reference. Omit implementation
languages, subprocess protocols, registration internals and build-tool details unless readers
must act on them. Do not copy engineering handoffs into public documentation.

The editorial pass checks intent, grammar, terminology, concise sentences, paragraph composition,
and whether each heading and CTA accurately describes its content or destination. Eliminate
ambiguity, contradictory promises, keyword repetition, unsupported superlatives, and generic filler.
Use direct sentences and full stops to separate ideas. Preserve the approved marketing English
wording during review. Report proposed editorial changes for a separate decision rather than
silently rewriting it for SEO. Every translation must preserve the same meaning and pass the
additional review contract below.

## Translation language and review

Use clear professional language, consistent second-person singular where direct address is
needed, and natural developer vocabulary. Preserve the English claims, conditions, and role
boundaries. Avoid literal calques, exaggerated capability claims, and suggesting universal
language support where only specific adapters exist.

| English concept | Spanish term | Galician term |
| --- | --- | --- |
| Architectural boundaries | Límites arquitectónicos | Límites arquitectónicos |
| Architectural policy | Política arquitectónica | Política arquitectónica |
| Developer-defined rules | Reglas definidas por el desarrollador | Regras definidas polo desenvolvedor |
| Coding agent | Agente de programación | Axente de programación |
| Finding | Hallazgo | Achado |
| Policy violation | Incumplimiento de la política | Incumprimento da política |
| Repair the code | Corregir el código | Corrixir o código |
| Relax the rules | Flexibilizar las reglas | Flexibilizar as regras |
| Required CI check | Comprobación obligatoria en CI | Comprobación obrigatoria en CI |
| Local Git hook | Hook local de Git | Hook local de Git |
| Semantic policy diff | Comparación semántica de políticas | Comparación semántica de políticas |
| Get started (action) | Empieza | Comeza |
| Get started with Valado | Empieza con Valado | Comeza con Valado |

Keep Valado, GitHub, Homebrew, CLI identifiers, flags, file paths, code, and schema keys literal.
Adapt sentence structure and punctuation naturally while keeping the technical meaning. Translate
titles, descriptions, accessibility text, empty/error states, and language-control labels as well
as visible paragraphs. Language choices use the native names in the shared locale registry.

Use normative Galician, not a word-for-word conversion of Spanish. Distinguish the interface
idioma from a programming linguaxe. Use ficheiro, compoñente, código fonte and contexto de
compilación consistently. Keep skill as the installer ecosystem's term. Review native Starlight
strings too and override wording that does not meet the same editorial standard. Preserve English
videos with Galician summaries and an accurate media-language label.

Review each translation twice: once against the English source for meaning and once as
target-language prose for naturalness and correctness. Record the source and review status. Finally
review the text in its rendered context, including mobile layout. A glossary is a consistency
aid. It does not establish that the full site's translations have been reviewed.

---
name: valado-policy
description: Create, review, validate, and explain Valado dependency-boundary policy for architecture layers, modules, packages, and imports. Use when defining or reviewing components, rules, selectors, contexts, capabilities, exceptions, or limits in valado.yaml, when checking policy validity or applicability with valado config check, or when interpreting valado check findings and results such as pass, violation, incomplete, or invalid-policy, or valado explain output.
---

# Valado policy

Valado checks developer-declared architectural boundaries through declarative fitness functions. Its
policy model is language-independent: components describe architectural units and rules describe
allowed direct dependencies. A source-language adapter supplies the analyzed units, dependency
kinds, and capability evidence. Valado reports results and does not enforce policy or edit source.

## Before writing policy

Establish the installed Valado version from its release metadata, or from `valado --version` if that
release provides it. Read the documentation and adapter reference that match that version. The
policy reference states which source units, dependency kinds, and capability evidence the adapter
can produce. Do not infer adapter support from the schema, examples, component names, or a command
flag. If you cannot establish that the installed release analyzes the project's language and
repository shape, state that coverage is uncertain and do not claim a pass.

Establish architectural intent from the request, the existing policy, and repository structure. Ask
only about unresolved decisions, such as which components own source paths, which dependencies are
intentional, who owns temporary exceptions, or whether incomplete evidence should block acceptance.
Do not infer intent from directory names alone. Do not change application source, weaken or delete
rules, or widen an allow list just to turn a result into pass. If a rule conflicts with intended
architecture, explain the tradeoff and ask.

## Language resources

Language-specific fields and evidence depend on the installed adapter. Confirm the installed
release version before routing a policy-writing task.

| Task | Check first | Route |
| --- | --- | --- |
| Compose or review a Go policy for a module rooted by `go.mod` or `go.work` | Go packages plus a Go adapter documented by the installed release | Read the [Go policy resource](references/go.md), then confirm details in that release's adapter documentation. |
| Compose or review a TypeScript or TSX policy | A TypeScript adapter documented by the installed release, and the selected `tsconfig` projects | Read the [TypeScript policy resource](references/typescript.md), then confirm details in that release's adapter documentation. |
| Compose or review policy for another language or a mixed repository | The source language, installed release version, and documented adapters | Check the installed release and its adapter documentation. No bundled language resource is provided here. |
| Adapter support or installed-version compatibility is unknown | The installed release version and adapter evidence | Report the uncertainty. Do not invent fields or claim a pass. |

Do not reuse Go-only fields such as `go.package` or `go.functions` for another language, and do not
add an adapter or project selector to the manifest. The schema does not prove adapter support, and a
bundled resource guides authoring for one adapter rather than proving coverage. The shared policy
model, result interpretation, and advisory semantics apply unchanged.

## Implementation and change workflow

Valado reports evidence. It does not enforce policy, approve architecture, or modify source. Default
to repairing code against the approved policy, and route workflow questions to the
[change workflow resource](references/workflow.md).

- Ordinary implementation leaves policy meaning and reached checking controls unchanged. Run the
  complete check on the result.
- A policy-only proposal changes only the configured policy path, with its rationale in the PR or MR
  description. It starts from the approved target, not a branch already carrying implementation
  changes.
- A semantic policy change plus any other changed path is a mixed change and never passes, even when
  the other file is a test, a document, a checking control, or one side of a rename. Splitting the
  edits across commits in one PR does not change the cumulative decision.
- No force, approved, intent, or migration flag waives that split. Do not edit the baseline, weaken
  a rule, widen an allow list, or add an exception to turn a result into pass.
- If the code cannot satisfy the approved policy, stop and report the architectural conflict. When
  neither code nor policy can safely go first, use separately reviewed finite steps: a policy-only
  bridge that recognizes both exact old and new paths, a code-only move, then a policy-only
  tightening.
- Technical readiness is not independent approval. The repository owner controls protected branches,
  mandatory trusted invocation, approval freshness, bypass actors, and separation of agent and
  approver credentials.

## Policy shape

A manifest pins `valado.soulcodex.link/v1alpha1` and requires `components`, `rules`, and `limits`.
Unknown keys are rejected. Duplicate keys, anchors, aliases, merge keys, and explicit tags are
rejected. `limits.max_findings` is required, positive, and at most 1000000. The default path is
`valado.yaml` at the repository root. Use `--config <file>` for another path, which must resolve
inside the root.

```yaml
apiVersion: valado.soulcodex.link/v1alpha1
components:
  domain:
    paths:
      - src/domain
  application:
    paths:
      - src/application
  infrastructure:
    paths:
      - src/infrastructure
rules:
  - id: domain-is-pure
    from: domain
    allow:
      components:
        - same: domain
      kinds:
        - standard-library
  - id: application-depends-on-domain
    from: application
    allow:
      components:
        - domain
      kinds:
        - project
        - standard-library
  - id: infrastructure-adapts
    from: infrastructure
    kind: composition
    allow:
      components:
        - "*"
      kinds:
        - project
        - standard-library
limits:
  max_findings: 100
```

Component names, rule IDs, declared context names, capability names, and exception IDs use
lower-kebab names. A component has exactly one selector form: `paths` with anchored slash-separated
selectors, or `imports.exact` for one direct external import. Path selectors support literal
segments, `*` for one segment, `**` for zero or more, `.` for the root, and `{context}` captures.
Exact imports are target classifiers only and are never first-party sources.

A source unit is selected by the single rule declared by any matching path component. `kind`
defaults to `standard`. If more than one matching component declares a rule, the unit is ambiguous
and the policy is invalid. There is no precedence by declaration order, component name, or selector
specificity. A unit with no matching rule is unclassified. `config check` treats an unclassified
source unit as `invalid-policy`, while `check` treats it as a violation.

`allow.components` accepts component names, `{same: name}` for the rule's own source component, and
`"*"` only in `composition` or `technical` rules. `"*"` expands only declared path components.
`allow.kinds` filters `project`, `external`, and `standard-library` edges. Omitting `kinds` does not
filter project or external edges, but still denies standard-library imports.

Contexts, capabilities, exceptions, and limits have stricter contracts. Declared contexts are
authoritative: captured values must appear in the declaration, and declared values that are not
observed remain valid. An omitted `contexts` key only reports observations. Capabilities admit only
the exact documented target API subset, not the whole package. The v1alpha1 capability object
carries an adapter-specific API block, so use only the block documented for the installed adapter
and never invent fields. When the installed adapter reports capability evidence as unavailable, do
not declare capabilities. Exceptions are exact, owned, and time-bounded. Read the
documentation site's policy reference, or the version-matched source fallback, before using these
features.

## Validate and interpret

Run `valado config check [root]` before relying on a policy. It validates the manifest, adapter
compatibility, and applicability. Its result is `pass`, `incomplete`, or `invalid-policy`, never
`violation`. It does not evaluate allowed or denied dependency edges.

Run `valado check [root]` to evaluate direct dependencies. Its result is `pass`, `violation`,
`incomplete`, or `invalid-policy`, with precedence `invalid-policy`, then `incomplete`, then
`violation`.

| Result | Meaning |
| --- | --- |
| `pass` | The analyzed scope conforms to the policy. This is not proof about unanalyzed source, unsupported languages, or transitive dependencies. |
| `violation` | A verified direct dependency is denied by the selected rule. |
| `incomplete` | Evidence is missing or inconclusive. Do not report this as pass. |
| `invalid-policy` | The manifest, policy applicability, or adapter compatibility is invalid. Resolve the policy or adapter issue, not the report. |

Text output is for people and is not a stable contract. JSON is the machine contract and is
canonical. Use `--format json` when another tool or agent will parse the result. Exit status is `0`
for a completed pass or comparison, `1` for a completed non-pass result, and `2` for an invalid
invocation or execution failure.

Findings may include a stable `f1_...` ID once semantic compilation succeeds. Use
`valado explain <finding-id> [root]` to rerun the same analysis and see the source, selected rule,
target, and decision. `explain` does not use a saved result. If the finding is not observed, treat
the result as `incomplete`, not a stale pass.

Treat every result as advisory evidence. Valado does not enforce policy. A pass is evidence about
the analyzed scope, not a guarantee of repository-wide coverage. Surface unresolved uncertainty to
the developer instead of claiming success. Use an exception only when the developer explicitly
accepts a temporary exact deviation with its required owner, reason, reference, and expiry.

## References

Use the public documentation site as the primary reference:
<https://docs.valado.soulcodex.link>. It may not be live yet. If a page is unavailable, use the
version-matched source references below or the documentation shipped with the installed release.

Packaged resources ship with this skill and resolve relative to this file:
[Go policy](references/go.md), [TypeScript policy](references/typescript.md), and
[change workflow](references/workflow.md). They teach authoring and workflow. The installed
release's own documentation remains authoritative for exact fields, flags, and results.

- Policy reference and advanced contracts:
  <https://docs.valado.soulcodex.link/reference/policy/>
- CLI results and findings:
  <https://docs.valado.soulcodex.link/reference/cli/> and
  <https://docs.valado.soulcodex.link/guides/findings/>
- First policy and examples:
  <https://docs.valado.soulcodex.link/guides/first-policy/> and
  <https://docs.valado.soulcodex.link/guides/getting-started/>
- Architecture concepts:
  <https://docs.valado.soulcodex.link/concepts/architecture/>

The modeline schema URL is informational: runtime validation uses the schema embedded in the
binary and does not fetch it.

Version-matched source fallbacks:

<!-- x-release-please-start-version -->
- Policy reference:
  <https://github.com/soulcodex/valado/blob/v0.3.2/website/documentation/src/content/docs/reference/policy.md>
- CLI and result reference:
  <https://github.com/soulcodex/valado/blob/v0.3.2/website/documentation/src/content/docs/reference/cli.md>
- Examples:
  <https://github.com/soulcodex/valado/tree/v0.3.2/examples>
<!-- x-release-please-end -->

Treat examples as conceptual guidance, not as proof that your project is analyzed. These source
links target the tagged release and may fail before that tag is published. Do not fetch anything
during analysis.

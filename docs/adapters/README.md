# Analysis adapters

Valado's policy core is language-independent. An adapter translates one language's source into the
dependency facts that core evaluates. Go owns policy compilation, applicability, canonical
verification, finding identity and rendering for every adapter.

Adapter support is release-specific. Read the documentation for the installed release and confirm
that it names the adapter you need. The policy schema, a component name or the presence of a command
flag does not prove that a release can analyze a language or repository shape.

## What an adapter supplies

An adapter emits one ordered stream of typed records describing:

- analyzed source units and their logical locations;
- direct dependency edges, classified as `project`, `external` or `standard-library`, with the
  resolved logical target unit for project edges;
- capability evidence only where the adapter documents it;
- safe diagnostics for missing or unsupported evidence.

An adapter does not decide policy meaning, finding identity, canonical framing, counts or digests,
result rendering, or enforcement. Those stay with the Go core. Missing or incompatible adapter
evidence is a non-pass result, never permission to weaken the check.

## Select an adapter

`--adapter go|typescript` selects the analysis used by `check`, `config check`, `explain`,
`policy diff`, `guard` and `hooks setup`. Go is the default.

Repeatable `--project` selects TypeScript configuration files relative to the repository root. It is
invalid for Go. Omitted TypeScript projects use the root `tsconfig.json` and its supported project
references. Explicit projects replace that default and form one normalized union, not separate
passing checks. `policy diff` and `guard` apply the same selection independently to each root.

Selection is a command input. The policy manifest has no adapter, project or priority field, and
Valado never infers a language from policy YAML, file extensions or subject scripts. Use the
installed release's command help for current flags, the
[normative schema](../../schemas/valado.schema.json) for the manifest shape, and the
[adapter architecture](ARCHITECTURE.md) and [guard contract](../dev/POLICY_GUARD.md) for current
boundaries. Version-match public CLI and policy pages before relying on them; they can lag the
installed release.

## Bundled adapters

### Go

Go analysis runs in process. It observes direct imports of packages selected from the root `go.mod`
or `go.work` in the local build context, without network resolution. It does not analyze transitive
dependencies. See the [Go policy resource](../../skills/valado-policy/references/go.md) and the
[runnable Go example](../../examples/go/README.md).

### TypeScript

TypeScript analysis reads static source facts from a separately prepared native collector. The
collector uses public Oxc parser, semantic and resolver APIs; the Go core keeps policy decisions and
canonical results. The supported configuration presets, static forms and limits are in
[TypeScript support](TYPESCRIPT.md).

## Boundaries and preparation

- [Adapter architecture](ARCHITECTURE.md) records the facts, verification and selection boundaries
  every adapter must preserve.
- A native adapter family must live outside every analyzed subject root. Checking never
  downloads, builds, installs or falls back to another family, PATH tool or subject-owned
  executable.
- Contributor preparation is separate from user installation and from checking. See the
  [native collector build contract](../dev/native-collector/BUILD.md) and
  [local quality setup](../dev/LOCAL_QUALITY_SETUP.md). Ordinary Go work needs no Rust.
- A supported user installation acquires compatible prebuilt components and does not require Rust,
  Cargo, Node, npm or Oxc setup.
- The [change guard](../dev/POLICY_GUARD.md) and [trusted GitHub Action](../dev/GITHUB_ACTION.md)
  contracts cover policy-change classification and CI checking.

A result is advisory evidence about the analyzed scope. Valado does not enforce policy, modify
source, configure protection or verify the design quality of an approved architecture.

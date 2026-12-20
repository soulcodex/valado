# TypeScript frontend/backend example

This is a source-analysis fixture for the TypeScript adapter, not a runnable
application. It has one deliberate dependency-boundary violation and needs no
package installation, lockfile, script or compiler build.

```text
examples/typescript
├── frontend/main.ts               # type import, re-export and literal lazy import
├── frontend/board.ts              # imports shared types and backend/service.ts
├── frontend/preferences.ts        # local lazy target
├── backend/service.ts             # imports shared types with .js spelling
├── shared/types.ts                # no local imports
├── tsconfig.json                  # one Bundler context for the declared files
├── valado.yaml                    # primary policy
└── valado-relaxed.yaml            # only adds frontend -> backend
```

[Architecture intent](architecture.md) describes the boundary. The policy denies
`frontend/board.ts` importing `backend/service.ts`. A module appearing in the
analyzed source graph is not permission to depend on it. The nested
[issue-board](issue-board/README.md) fixture has its own selection and policy and
is never part of this context.

## Run

Use a Valado build with the TypeScript adapter selected:

```sh
cd examples/typescript

valado config check . --adapter typescript
valado check . --adapter typescript
```

`config check` validates the policy and its applicability and exits `0`. `check`
reports one `dependency-not-allowed` finding and exits `1`:

- source `frontend/board.ts` (component `frontend`), line 3
- target `backend/service.ts` (kind `project`)
- rule `frontend-boundary`

The summary contains `units: 5`, `edges: 6`, `violations: 1` and
`truncated: false`. The three frontend sources cover the authored type import,
the re-export and the supported literal `import("./preferences.js")`, alongside
the backend-to-shared type import.

Explain the finding by copying its reported `f1_...` ID:

```sh
valado explain <finding-id> . --adapter typescript
```

The candidate policy allows only the frontend-to-backend edge:

```sh
valado check . --adapter typescript --config valado-relaxed.yaml
```

That check passes with the same five units and six edges. To repair instead of
relaxing, copy this fixture and remove the backend import and its use from the
copy. The original policy then passes with five edges. Never edit the tracked
example to make a check pass.

The root `tsconfig.json` uses one narrow Bundler context, so no second compiler
context and no duplicate ownership of the same sources exist. See the
[adapter boundary](../../docs/adapters/architecture.md), the
[supported TypeScript scope](../../docs/adapters/typescript.md) and the
[CLI reference](../../website/documentation/src/content/docs/reference/cli.md).

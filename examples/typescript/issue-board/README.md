# TypeScript issue-board example

This independently authored TSX fixture teaches app, page, component, state and
data roles. It is not a runnable React application: it has no ReactDOM mount,
router, build script, package lock or subject dependency installation, and it
makes no compiler typecheck claim.

```text
issue-board
├── src/main.tsx                         # composes the app
├── src/app/App.tsx                      # composes the page
├── src/pages/BoardPage.tsx              # page uses board, state and types
├── src/components/board/BoardColumn.tsx # same-directory ./IssueCard
├── src/components/board/IssueCard.tsx
├── src/components/ui/Badge.tsx          # deliberate useBoard dependency
├── src/hooks/useBoard.ts                # plain typed board-state store
├── src/services/boardApi.ts
├── src/lib/http.ts
├── src/types/board.ts
├── src/types/index.ts                   # named type-only re-export
├── tsconfig.json                        # one Bundler context
├── valado.yaml                          # primary policy
└── valado-relaxed.yaml                  # only adds ui -> hooks
```

[Architecture intent](ARCHITECTURE.md) defines the roles. The shared `Badge`
importing board-specific `hooks/useBoard` is the sole deliberate denied edge.
The state store is ordinary typed TypeScript, so the fixture needs no fake React
package, ambient declarations or external target. The `@/*` alias, the
same-directory import and the type re-export express source dependencies but
grant no architectural permission. JSX is authored syntax here, not an emitted
JSX-runtime import graph.

The role layout follows recurring application/page/component/state/data
organization in
[Bruno](https://github.com/usebruno/bruno/tree/47894ec108c9c102670f611e5df847cddc3ce9eb/packages/bruno-app/src).
No upstream code or assets are copied.

## Run

Use a Valado build with the TypeScript adapter selected, and this directory as
the explicit root:

```sh
cd examples/typescript/issue-board

valado config check . --adapter typescript
valado check . --adapter typescript
```

`config check` passes and exits `0`. `check` reports one
`dependency-not-allowed` finding and exits `1`:

- source `src/components/ui/Badge.tsx` (component `ui`), line 1
- target `src/hooks/useBoard.ts` (kind `project`)
- rule `ui-uses-lib-types`

The summary contains `units: 11`, `edges: 16`, `violations: 1` and
`truncated: false`. Copy the reported `f1_...` ID to explain the decision:

```sh
valado explain <finding-id> . --adapter typescript
```

Only that role edge is relaxed:

```sh
valado check . --adapter typescript --config valado-relaxed.yaml
```

The relaxed check passes with the same eleven units and sixteen edges. To repair
under the original policy, copy this fixture and remove the `useBoard` import
and its use from `Badge` in the copy. The check then passes with fifteen edges.

See the [TypeScript scope](../../../docs/adapters/TYPESCRIPT.md) and the
[CLI reference](../../../website/documentation/src/content/docs/reference/cli.md).

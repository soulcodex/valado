# Issue-board boundary

This independently authored TSX source fixture uses familiar app, page, component, state and data
roles. It is not a runnable React application or a prescribed DDD/hexagonal layout. Folder names
communicate intent, while the declared policy determines allowed dependencies.

| Source role | Allowed project targets besides its own files |
| --- | --- |
| Main/app | Pages |
| Pages | Board components, hooks, services, types |
| Board components | Shared UI, hooks, lib, types |
| Shared UI | Lib, types |
| Hooks | Services, lib, types |
| Services | Lib, types |
| Lib | Types |
| Types | None |

The deliberate forbidden edge is shared `components/ui/Badge.tsx` importing board-specific
`hooks/useBoard`. A reusable badge should not obtain board state. The relaxed policy changes only
that permission. Repair removes the inappropriate dependency instead of granting it implicitly.

The `@/*` alias, same-directory component imports, explicit type imports and TSX source syntax do
not create architectural permission. This fixture describes authored source dependencies, not
compiler-generated JSX helpers, a rendered UI, framework execution or a complete runtime graph.
Its typed board-state/data source is local, so no fake React package, external dependency install
or ambient declaration scaffolding is needed for the architectural lesson.

The role layout is inspired by the recurring application/page/component/state/data organization in
[Bruno](https://github.com/usebruno/bruno/tree/47894ec108c9c102670f611e5df847cddc3ce9eb/packages/bruno-app/src).
No upstream code or assets are copied. This fixture contains no Vue or Svelte sources. The fixture
has independent inputs and policy from the [frontend/backend example](../README.md).
See [the example journey](README.md) and [TypeScript scope](../../../docs/adapters/TYPESCRIPT.md).

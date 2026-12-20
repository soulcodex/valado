# Frontend/backend boundary

The frontend may use its own files and shared types, but may not import backend implementation.
The backend may use its own files and shared types. Shared types depend on neither side.

| Source role | Allowed project targets |
| --- | --- |
| Frontend | Frontend, shared |
| Backend | Backend, shared |
| Shared | Shared |

`frontend/board.ts` deliberately imports `backend/service.ts`. The primary policy denies that
source dependency. The relaxed policy adds only the frontend-to-backend permission. Seeing a
module in the selected source graph is not permission to depend on it. Type-only imports,
re-exports, aliases and supported literal-lazy imports still express authored dependencies.

This is one narrow Bundler source context over frontend/backend/shared files, not a runnable app
or a compiler build. The independent nested [issue-board](issue-board/README.md) has its own
selection and policy. The parent context does not select it. No installed dependency, subject
script or generated target is needed to explain these architectural boundaries.

[The example journey](README.md) uses actual config/check results, a one-permission relaxed policy
and repair under the original policy. The [adapter boundary](../../docs/adapters/architecture.md)
and [supported scope](../../docs/adapters/typescript.md) distinguish source evidence from policy
and runtime behavior.

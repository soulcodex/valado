# internal/application

Read `docs/dev/ARCHITECTURE.md` and `docs/dev/CODE_STYLE_AND_GUIDES.md` before changing a use case or port.

Local invariant: application packages depend on domain values and the small ports they own. They never import a concrete adapter or an external representation that an adapter must translate.

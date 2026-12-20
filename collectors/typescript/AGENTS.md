# TypeScript collector context router

This router applies to the private Rust facts crate. If entering here directly, read the
[repository router](../../AGENTS.md) first. Load only matching rows below, not every linked guide.
Contributor guidance lives under `docs/dev/`, not in public website content.

## Always on

- Produce facts through public Oxc APIs. The only structural exception is recognizing supported
  top-level Vue single-file-component block envelopes and script attributes; Oxc still owns
  JavaScript/TypeScript parsing, local bindings, specifiers and resolution. No custom JavaScript
  parser, cross-block binder, module resolver or invented edges. Go owns policy and canonical
  verification. Keep public Oxc/vendor types inside the facts boundary.
- Treat subject files as data. Never execute subject scripts, config, plugins, hooks or builds,
  install subject dependencies or mutate original source/Git metadata.
- Authored Rust source/tests/helpers have a hard 300-physical-line cap. Preserve SoC/SRP, idiomatic
  ownership and self-explanatory code. Avoid boilerplate comments and artificial file splitting.

## Context routes

| When the task affects | Read before changing or running it |
| --- | --- |
| Rust source, helpers or implementation review | [Collector quality](../../docs/dev/COLLECTORS.md#quality). |
| Test selection, assertions, fixtures or test-value review | [Collector tests](../../docs/dev/COLLECTORS.md#testing). |
| Cargo dependencies, toolchain, build, lint or test execution | [Collector build](../../docs/dev/COLLECTORS.md#build-and-execution). |

Load additional repository/global guidance only when its own trigger matches. Do not treat a
line-count or lint result as proof of responsibility ownership, useful tests or runtime
qualification.

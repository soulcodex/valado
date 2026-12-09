# TypeScript collector context router

This router applies to the private Rust facts crate. If entering here directly, read the
[repository router](../../AGENTS.md) first. Load only matching rows below, not every linked guide.
Contributor guidance lives under `docs/dev/`, not in public website content.

## Always on

- Produce facts through public Oxc APIs. No custom parser, binder, module resolver or invented
  edges. Go owns policy and canonical verification. Keep public Oxc/vendor types inside the facts
  boundary.
- Treat subject files as data. Never execute subject scripts, config, plugins, hooks or builds,
  install subject dependencies or mutate original source/Git metadata.
- Authored Rust source/tests/helpers have a hard 300-physical-line cap. Preserve SoC/SRP, idiomatic
  ownership and self-explanatory code. Avoid boilerplate comments and artificial file splitting.

## Context routes

| When the task affects | Read before changing or running it |
| --- | --- |
| Rust source, tests, helpers or implementation review | [Code-quality gates](../../docs/dev/native-collector/QUALITY.md). |
| Test selection, assertions, fixtures or test-value review | [Test value](../../docs/dev/native-collector/TESTING.md). |
| Cargo dependencies, features, toolchain, build, lint or test execution | [Build and execution](../../docs/dev/native-collector/BUILD.md). |

Load additional repository/global guidance only when its own trigger matches. Do not treat a
line-count or lint result as proof of responsibility ownership, useful tests or runtime
qualification.

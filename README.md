# Valado

Valado is an advisory Go dependency-boundary CLI. It evaluates declared dependency boundaries and
reports findings without enforcing them.

![Valado mascot](docs/assets/valado-pet.png)

## Commands

- `valado init [root] --config <file>` writes a starter policy file without
  overwriting an existing path.
- `valado config check [root] --config <file> --format text|json` validates a
  policy and adapter compatibility.
- `valado check [root] --config <file> --format text|json` evaluates direct
  dependency permissions.
- `valado explain <finding-id> [root] --config <file> --format text|json`
  replays the full analysis for one finding.
- `valado policy diff <base-root> <candidate-root> --format text|json` compares
  semantic policies.

Use `--format json` for scripts, CI, and other automation. Text output is for
people.

## License

Valado is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).

The `docs/assets/valado-pet.png` asset is part of this repository and is licensed under the same
Apache-2.0 terms.

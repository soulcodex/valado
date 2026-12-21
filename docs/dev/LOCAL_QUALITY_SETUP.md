# Local quality tool setup

`scripts/setup.sh` is the maintainer-owned entrypoint for preparing local
quality checks. It is not used by CI and is not the public standalone
`install.sh`. CI keeps its pinned setup actions and runner image. This script
only prepares a developer checkout.

## Supported hosts

macOS and Linux on x86_64 or aarch64. The script stops on other hosts or
architectures, including native Windows. It uses POSIX shell, `mktemp`, and the
tools listed below.

## Quick start

From the repository root, check the prepared state without network access or
installation:

```sh
scripts/setup.sh
scripts/setup.sh --check
```

Prepare the checkout-local ShellCheck, uv-locked Python quality, Pyrefly, and
pinned deadcode environments when the tools are missing or incompatible:

```sh
scripts/setup.sh --install
```

The default and `--check` modes are identical. `--install` requires network
access to the official ShellCheck release assets when no matching system binary
exists, the official Pyrefly release archive, the Python package index, the
uv-managed Python download when no host Python 3.12 exists, and the Go module
proxy and checksum database for the pinned deadcode command and prepared product
modules. The Python quality environment is synchronized from `ci/uv.lock` by uv
`0.13.9`. It installs only the pinned development tools and their locked
transitives, never the Valado product. Deadcode acquisition keeps normal Go
checksum verification enabled and publishes only a metadata-verified binary.
Neither mode accesses release credentials.

## Required tools

| Tool | Version | Ownership | Used by |
| --- | --- | --- | --- |
| Go | `1.27.4` | External, install separately | Build, tests, vet, example smoke |
| GolangCI-Lint | `2.15.0` | External, install separately | Go lint |
| Deadcode | `golang.org/x/tools/cmd/deadcode@v0.54.0` | Managed by `scripts/setup.sh --install` | Go production reachability gate |
| rumdl | `0.3.5` | External, install separately | Markdown check and format |
| ShellCheck | `0.11.0` | External or project-local | Shell script lint |
| GnuPG | 2.x, reported version | External, install separately | Release-verifier tests, no credentials read |
| uv | `0.13.9` | External, install separately | `--install` only |
| Python | `3.12.x` | Project-local virtual environment | Python quality checks and verifier tests |
| Ruff | `0.17.7` | Project-local virtual environment | Python format and lint |
| pymaxlines | `0.7.0` | Project-local virtual environment | Python file and function limits |
| Pylint | `4.2.0` | Project-local virtual environment | Complementary Python import-cycle, resource, and encoding checks |
| Pyrefly | `1.5.3` | Project-local native binary | Strict Python type checking |

Version sources are the workflow callers and shared workflows under `.github/workflows/` for the CI
pins, `ci/pyproject.toml` for Ruff, Pylint, pymaxlines, and strict Pyrefly
configuration, and `ci/uv.lock` for the locked Python quality packages and transitives.
ShellCheck archives and fixed SHA-256
digests come from the official
[v0.11.0 release](https://github.com/koalaman/shellcheck/releases/tag/v0.11.0)
and the cross-checked
[shellcheck-py packaging configuration](https://github.com/shellcheck-py/shellcheck-py/blob/main/setup.cfg).
Pyrefly archives and fixed per-host SHA-256 digests come from the official
[v1.5.3 release](https://github.com/pyrefly-org/pyrefly/releases/tag/1.5.3).
Neither tool is a product dependency. Neither enters the Go module, images, or
release archives.

The script never installs or changes Go, GolangCI-Lint, rumdl, GnuPG, or uv. It
reports the required version and stops when one is missing or incompatible.
ShellCheck, Pyrefly, and deadcode are exceptions: install mode provisions the
pinned ShellCheck and Pyrefly binaries and the pinned official deadcode command.
Go commands run with `GOTOOLCHAIN=local`, so the check cannot download another
Go toolchain.

## Optional tools

These are not checked or installed by `scripts/setup.sh`:

- TypeScript collector work needs Rust `1.100.1`, including rustfmt and
  Clippy, prepared separately. The release verifier tests also use Rust
  `1.100.1` with the `rust-docs` component for collector packager fixtures. Those
  cases skip when it is absent. Ordinary Go work needs no Rust. See the
  [collector build and integration contract](COLLECTORS.md).
- Website work needs its own Node and pnpm versions from
  `website/package.json`. Follow the [website operations guide](../../website/docs/OPERATIONS.md)
  and run pnpm from `website/`.
- Workflow static validation uses actionlint `1.7.12` as a host binary. CI uses
  the SHA-pinned `eifinger/actionlint-action`, which validates the Linux amd64
  archive checksum, checks every workflow and a native version assertion checks
  the downloaded executable. Do not run that Linux binary directly on macOS.
- Release-only validation uses GoReleaser `2.20.3`, go-licenses `2.0.1`,
  cargo-about `0.9.3`, and `gh`. Release workflows install cargo-about into an
  owned runner path with `cargo install cargo-about --version 0.9.3 --locked
  --features cli --root`; the upstream tool lock currently reports yanked
  `serde 1.0.229` dependency warnings during install, which are recorded and
  not suppressed. Release keys, tokens, and publication credentials are never
  read. Follow [CI and release](CI_AND_RELEASE.md) and
  [release verification](RELEASE_VERIFICATION.md).

GnuPG is an ordinary local prerequisite because the release-verifier tests
create disposable signing keys. That is separate from the production signing
key used by the release workflow.

## Check mode

`scripts/setup.sh` and `scripts/setup.sh --check` verify command availability
and exact versions without fetching, installing, or replacing tools. The check:

- does not invoke `uvx` or `uv tool run`.
- reads only the prepared checkout-local ShellCheck, Pyrefly, and Python
  environments, or matching system tools.
- verifies actual `--version` output for every pinned tool, including the
  prepared native Pyrefly binary.
- does not run the quality gates themselves and does not write project state.

It exits nonzero and lists every failed requirement with the next action. The
check is safe to run offline and repeatedly. It does not edit shell startup
files or the `PATH`.

## Install mode

`scripts/setup.sh --install` first rechecks every external prerequisite and stops before creating
project state if one is missing or incompatible. ShellCheck is handled separately so a missing or
wrong system copy can be replaced by the pinned project-local binary.

It then prepares only the ignored areas under `.venv-quality/`:

- ShellCheck when no compatible system copy exists.
- The pinned native Pyrefly executable, not a Python launcher dependency.
- The locked Python quality environment from `ci/uv.lock` with uv and Python 3.12. It uses a managed
  interpreter under `.venv-quality/uv-python` with `--no-bin` when no host `python3.12` exists.

Downloads verify fixed SHA-256 archive digests, extract only the named binary, verify its version,
use private temporary directories removed on success or failure, and leave unmanaged installations
untouched. The upstream release archives are mutable. Fixed digests pin bytes but are not
independent signatures. ShellCheck installation needs `curl`, xz-capable `tar` and `sha256sum` or
`shasum`. Pyrefly needs gzip-capable `tar` and a SHA-256 tool.

The install never uses `sudo`, global package installs, remote shell scripts, shell startup changes
or `PATH` changes. It is idempotent. Compatible state is verified and left untouched, provisioning
replaces no existing binary, and an existing incompatible path is reported instead of overwritten.
The Python environment never installs the Valado product.

## State, cleanup, and recovery

All project-local state is under `.venv-quality/`, which is ignored by
Git. The directory is a tool container, not itself a virtual environment. The
Python environment is `.venv-quality/python`.

Contents:

| Path | Contents |
| --- | --- |
| `shellcheck/0.11.0/` | Pinned ShellCheck binary when no matching system copy exists |
| `pyrefly/1.5.3/` | Pinned native Pyrefly binary |
| `python/` | Locked Python 3.12 environment with Ruff, Pylint, and pymaxlines |
| `deadcode/v0.54.0/deadcode` | Pinned deadcode analyzer |
| `deadcode/context/{home,config}/` | Owned Go HOME and XDG config with telemetry off |
| `deadcode/cache/` | Owned Go build, module, path, and temporary caches |
| `uv-cache/`, `uv-python/` | Install caches and any uv-managed Python |

Each checkout or worktree has its own state. Remove the whole directory to free
space or reset the environment. Go module cache directories are read-only, so
restore owner write permission first:

```sh
chmod -R u+w .venv-quality
rm -rf .venv-quality
```

Recovery rules:

- A wrong external tool version is not changed automatically. Install the pinned version with its
  official package manager, then rerun the check. `--install` provisions ShellCheck, Pyrefly, and
  deadcode.
- If install reports incompatible project-local ShellCheck, Pyrefly, deadcode or other project
  state, remove only the reported version directory or generated environment and rerun `--install`,
  for example `.venv-quality/shellcheck/0.11.0`, `.venv-quality/pyrefly/1.5.3` or
  `.venv-quality/deadcode/v0.54.0`. Preserve `.venv-quality/python` if it may still be needed. Never
  remove a user-level tool binary.
- If a ShellCheck or Pyrefly download, checksum, extraction or version check fails, private
  temporary files are removed and nothing moves into state. Check network access and the `curl`,
  `tar` and SHA-256 prerequisites.
- A failed or interrupted deadcode install removes newly owned staging and verified binary state.
  An incompatible existing `.venv-quality/deadcode/v0.54.0` is preserved and reported. Check mode
  refuses missing or non-off owned Go context before any Go subprocess and never changes user Go
  configuration.
- A missing, corrupt or stale lock must be restored to match `ci/pyproject.toml`. `--check` and
  `--install` refuse it before installing.
- If `uv sync --locked` fails for a missing or incompatible offline cache, or uv leaves a partial
  directory, remove only that partial directory, confirm PyPI or Python download access, and retry
  `--install`. Repeat the offline `--check` afterwards. No global fallback is attempted.
- If uv is missing or not `0.13.9`, install that version separately. The script does not upgrade or
  downgrade it. If host Python 3.12 is missing, install mode uses the bounded uv-managed interpreter
  under the ignored state directory, which needs network access.
- An unsupported host or architecture stops with an actionable error. Native Windows is
  unsupported. Use macOS, Linux or a Linux environment.

## Direct commands

These are the commands the setup enables. Run them from the repository root.

Shell scripts, including nested and hidden tracked files:

```sh
shellcheck --version
git ls-files -z -- '*.sh' | xargs -0 -r shellcheck --
```

If `--install` provisioned the project-local binary, use
`.venv-quality/shellcheck/0.11.0/shellcheck` in place of `shellcheck`. The
version must report `0.11.0`. CI runs the same discovery with the runner's
preinstalled binary.

Go and Markdown:

```sh
GOTOOLCHAIN=local go version
GOTOOLCHAIN=local go test ./...
go vet -tags integration ./... ./internal/adapters/analysis/typescript/testdata/collector
git ls-files -z '*.go' | xargs -0 -r gofmt -l
golangci-lint config verify
golangci-lint run --build-tags integration ./... ./internal/adapters/analysis/typescript/testdata/collector
ci/deadcode/test.sh .venv-quality/deadcode/v0.54.0/deadcode
ci/deadcode/check.sh .venv-quality/deadcode/v0.54.0/deadcode
actionlint .github/workflows/*.yml
rumdl check .
rumdl fmt --check .
git ls-files -z -- '*.md' '*.mdx' | \
  xargs -0 -r .venv-quality/python/bin/python ci/markdown/check.py
```

### Deadcode gate

The Go quality gate pins `golang.org/x/tools/cmd/deadcode@v0.54.0` and verifies
`go version -m` command path `golang.org/x/tools/cmd/deadcode` and module identity
`golang.org/x/tools v0.54.0`. Local `--install` publishes
`.venv-quality/deadcode/v0.54.0/deadcode` from an owned staging directory using
the pinned host Go and explicit `GOBIN`. It prepares the owned telemetry-off
HOME/XDG context under `.venv-quality/deadcode/context/` with `go telemetry off`,
then prepares product modules in `.venv-quality/deadcode/cache/` with normal
checksum verification. Check mode uses that context for Go metadata and refuses
missing or non-off state before any Go subprocess. It never creates state or
changes user or global Go configuration.

`ci/deadcode/check.sh <path>` owns the fixed production gate. It runs the
prepared host tool sequentially for `darwin_amd64`, `darwin_arm64`,
`linux_amd64`, and `linux_arm64` with `CGO_ENABLED=0`, `-test=false`, no extra
tags, `-generated=true`, report filter `^github\.com/soulcodex/valado($|/)`, and
production roots `./cmd/... ./internal/... ./schemas`. Analysis uses read-only
module mode offline and only prepared owned caches and cleanup-scoped reports.
Output is configuration-labelled native text findings. Exit `0` requires all four
invocations to succeed with empty stdout. Exit `1` reports findings. Exit `2`
reports a missing tool, load, analyzer, or prepared-state failure. Do not use JSON,
intersect reports, or add test roots to satisfy production.

Deadcode checks function and method reachability only. It does not find unused
types, constants, or variables, conservative reflection can retain dead methods,
and tests are excluded from production reachability. `ci/deadcode/test.sh <path>`
runs the real pinned analyzer against small fixture modules for reachable
interface use, orphan exported constructors, test-only callers, Darwin-only dead
functions, invalid Go source, and missing analyzer or context failures.

The Markdown physical-line checker enforces the 350-line maximum over every
tracked `.md` and `.mdx` file through rumdl's pinned experimental export/report
protocol. It is separate from normal `rumdl check` and `fmt`, which still own
width, formatting, MD057 relative links and MD051 anchors. The checker exits
`0` clean, `1` findings, and `2` for an input, tool or protocol failure.

Python quality, using the prepared environment and
`ci/pyproject.toml`:

```sh
.venv-quality/python/bin/ruff format --check --config ci/pyproject.toml ci .
.venv-quality/python/bin/ruff check --no-cache --config ci/pyproject.toml ci .
.venv-quality/python/bin/pymaxlines --config ci/pyproject.toml ci .
PYTHONPATH="$PWD/ci/policy-guard:$PWD/ci/release:$PWD/ci/markdown" \
  .venv-quality/python/bin/pylint --rcfile ci/pyproject.toml \
  --recursive=y ci/policy-guard ci/release ci/markdown
```

Pylint keeps its fatal and parser failures non-passing even though only
`cyclic-import`, `consider-using-with`, and `unspecified-encoding` are enabled.
The explicit sibling `PYTHONPATH` lets the import-cycle rule resolve all three
support scopes without executable configuration.

Pyrefly, using the same strict configuration as CI:

```sh
.venv-quality/pyrefly/1.5.3/pyrefly check \
  --config ci/pyproject.toml
```

Ruff requires explicit function input/output annotations, including test helpers.
Pyrefly checks every support module and test, rejects incompatible arguments and
returns, and rejects `Any` escaping a concrete return type. Keep raw JSON ingress
as `object` until validation narrows it. Malformed-input fixtures may still accept
`object` rather than pretending to satisfy a valid record contract.

CLI consumers use owned argument types without `Namespace`'s dynamic attribute
fallback. Flat parsers populate annotation-only destinations through argparse's
`namespace=` parameter. Do not initialize those fields before parsing, because
existing values override parser defaults. Subcommand parsers narrow selected
values into command-specific records before dispatch.

Release-verifier tests, using the local Python 3.12 environment:

```sh
GOTOOLCHAIN=local go mod download
.venv-quality/python/bin/python ci/release/test_verify.py
```

### TypeScript collector (optional)

`scripts/setup.sh` neither installs nor checks Rust, and ordinary Go commands do not build collector
inputs. Collector build, test and integration preparation is in the
[collector guide](COLLECTORS.md#build-and-execution). `--install` does not perform it.

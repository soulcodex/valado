# Local quality tool setup

`scripts/setup.sh` is the maintainer-owned entrypoint for preparing local
quality checks. `scripts/check-go.sh` is the shared Go-quality entry point for
local checks and CI. `scripts/setup.sh` is not used by CI and is not the public
standalone `install.sh`. CI keeps its pinned setup actions and runner image,
installs the pinned Go tools, and invokes `scripts/check-go.sh`.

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

Prepare the checkout-local ShellCheck, uv-locked Python quality, Pyrefly
environments, and pinned deadcode binary when the tools are missing or
incompatible:

```sh
scripts/setup.sh --install
```

Run the shared Go-quality checks:

```sh
scripts/check-go.sh
```

The default and `--check` modes are identical. `--install` requires network
access to the official ShellCheck release assets when no matching system binary
exists, the official Pyrefly release archive, the Python package index, and the
uv-managed Python download when no host Python 3.12 exists. It installs deadcode
with `go install golang.org/x/tools/cmd/deadcode@v0.54.0` into the ignored
checkout-local tool directory using the normal Go environment, module cache and
checksum database, and may download the module when it is not cached. The Python
quality environment is synchronized from `ci/uv.lock` by uv `0.13.9`. It
installs only the pinned development tools and their locked transitives, never
the Valado product. Neither mode accesses release credentials.

## Required tools

| Tool | Version | Ownership | Used by |
| --- | --- | --- | --- |
| Go | `1.27.4` | External, install separately | Build, tests, vet, deadcode install, example smoke |
| GolangCI-Lint | `2.15.0` | External, install separately | Go lint |
| deadcode | `0.54.0` | Project-local Go install into `.venv-quality/bin` | Go production deadcode check |
| rumdl | `0.3.5` | External, install separately | Markdown check and format |
| ShellCheck | `0.11.0` | External or project-local | Shell script lint |
| GnuPG | 2.x, reported version | External, install separately | Release-verifier tests, no credentials read |
| uv | `0.13.9` | External, install separately | `--install` only |
| Python | `3.12.x` | Project-local virtual environment | Python quality checks and verifier tests |
| Ruff | Locked in `ci/uv.lock` | Project-local virtual environment | Python format and lint |
| pymaxlines | Locked in `ci/uv.lock` | Project-local virtual environment | Python file and function limits |
| Pylint | Locked in `ci/uv.lock` | Project-local virtual environment | Complementary Python import-cycle, resource, and encoding checks |
| Pyrefly | `1.5.3` | Project-local native binary | Strict Python type checking |

Version sources are the workflow callers and shared workflows under `.github/workflows/` for the CI
pins, `scripts/setup.sh` for local provisioning pins, `ci/pyproject.toml` for the Ruff, Pylint, and
pymaxlines requirements and strict Pyrefly configuration, and `ci/uv.lock` for the resolved Python
quality package versions and transitives. ShellCheck archives and fixed SHA-256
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
pinned binaries. ShellCheck and Pyrefly use verified official release archives;
deadcode uses ordinary pinned `go install` with normal Go module verification.
Go commands run with `GOTOOLCHAIN=local`, so the check cannot download another Go
toolchain.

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
and required versions without fetching, installing, or replacing tools. The check:

- does not invoke `uvx` or `uv tool run`.
- uses only the prepared checkout-local ShellCheck, Pyrefly, deadcode, and
  Python environments, or matching system tools.
- verifies actual `--version` output for pinned tools, including the prepared
  native Pyrefly binary, and reports the installed Ruff, pymaxlines, and Pylint
  versions.
- verifies the Python quality environment matches `ci/uv.lock` with offline
  `uv sync --locked --check`.
- verifies deadcode's installed command path and `v0.54.0` module version from
  `go version -m`.
- does not run the quality gates themselves and does not modify the locked
  Python environment or lock files.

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
- The pinned deadcode binary from `golang.org/x/tools/cmd/deadcode@v0.54.0` via
  ordinary `go install` with `GOBIN` set to `.venv-quality/bin`.
- The locked Python quality environment from `ci/uv.lock` with uv and Python 3.12. It uses a managed
  interpreter under `.venv-quality/uv-python` with `--no-bin` when no host `python3.12` exists.

ShellCheck and Pyrefly downloads verify fixed SHA-256 archive digests, extract only the named
binary, verify its version, use private temporary directories removed on success or failure, and
leave unmanaged installations untouched. The upstream release archives are mutable. Fixed digests
pin bytes but are not independent signatures. ShellCheck installation needs `curl`, xz-capable `tar`
and `sha256sum` or `shasum`. Pyrefly needs gzip-capable `tar` and a SHA-256 tool. Deadcode uses the
normal Go module proxy and checksum database with the standard Go module and build caches; it
changes no module files and installs no global binary.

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
| `bin/deadcode` | Pinned deadcode binary installed by `go install` |
| `shellcheck/0.11.0/` | Pinned ShellCheck binary when no matching system copy exists |
| `pyrefly/1.5.3/` | Pinned native Pyrefly binary |
| `python/` | Locked Python 3.12 environment with Ruff, Pylint, and pymaxlines |
| `uv-cache/`, `uv-python/` | Install caches and any uv-managed Python |

Each checkout or worktree has its own state. Remove the whole directory to free
space or reset the environment:

```sh
rm -rf .venv-quality
```

Recovery rules:

- A wrong external tool version is not changed automatically. Install the pinned version with its
  official package manager, then rerun the check. `--install` provisions ShellCheck, Pyrefly, and
  deadcode.
- If install reports incompatible project-local ShellCheck, Pyrefly or other project state, remove
  only the reported version directory or generated environment and rerun `--install`, for example
  `.venv-quality/shellcheck/0.11.0` or `.venv-quality/pyrefly/1.5.3`. Preserve
  `.venv-quality/python` if it may still be needed. Never remove a user-level tool binary.
- If a ShellCheck or Pyrefly download, checksum, extraction or version check fails, private
  temporary files are removed and nothing moves into state. Check network access and the `curl`,
  `tar` and SHA-256 prerequisites.
- If deadcode `go install` fails, check Go module access, module cache and checksum-database
  settings, then rerun `--install`. Its binary stays under `.venv-quality/bin/deadcode`.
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

Go quality, using the prepared tools and shared local/CI entry point:

```sh
scripts/check-go.sh
```

It runs tracked Go formatting, CLI build, `go vet -tags integration ./...
./internal/adapters/analysis/typescript/testdata/collector`, `golangci-lint
config verify` and `golangci-lint run`, production deadcode, tests, race tests
and the existing Go example smoke checks. Production deadcode uses
`CGO_ENABLED=0`, no `-test`, the exact module filter
`^github\.com/soulcodex/valado($|/)`, and `./cmd/... ./internal/... ./schemas`
sequentially for `darwin_amd64`, `darwin_arm64`, `linux_amd64` and
`linux_arm64`. It preserves a failed deadcode command's exit status and fails on
non-empty native output.

Shell scripts, including nested and hidden tracked files:

```sh
shellcheck --version
git ls-files -z -- '*.sh' | xargs -0 -r shellcheck --
```

If `--install` provisioned the project-local binary, use
`.venv-quality/shellcheck/0.11.0/shellcheck` in place of `shellcheck`. The
version must report `0.11.0`. CI runs the same discovery with the runner's
preinstalled binary.

Markdown and workflows:

```sh
actionlint .github/workflows/*.yml
rumdl check .
rumdl fmt --check .
git ls-files -z -- '*.md' '*.mdx' | \
  xargs -0 -r .venv-quality/python/bin/python ci/markdown/check.py
```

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

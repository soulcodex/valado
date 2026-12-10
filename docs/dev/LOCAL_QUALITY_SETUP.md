# Local quality tool setup

`scripts/setup.sh` is the maintainer-owned entrypoint for preparing local
quality checks. It is not used by CI and is not the public standalone
`install.sh`. CI keeps its pinned setup actions and runner image; this script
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

Prepare the checkout-local ShellCheck, Python, and Pyright environments when
the system copies are missing or incompatible:

```sh
scripts/setup.sh --install
```

The default and `--check` modes are identical. `--install` requires network
access to the official ShellCheck release assets when no matching system binary
exists, the npm and Python package registries, and the uv-managed Python
download when no host Python 3.12 exists. Neither mode accesses release
credentials.

## Required tools

| Tool | Version | Ownership | Used by |
| --- | --- | --- | --- |
| Go | `1.27.4` | External; install separately | Build, tests, vet, example smoke |
| GolangCI-Lint | `2.15.0` | External; install separately | Go lint |
| rumdl | `0.3.5` | External; install separately | Markdown check and format |
| ShellCheck | `0.11.0` | External or project-local | Shell script lint |
| GnuPG | 2.x, reported version | External; install separately | Release-verifier tests; no credentials read |
| Node.js | `14` or newer | External; install separately | Pyright runtime |
| npm | any supported version | External; install separately | `--install` only |
| uv | `0.13.9` | External; install separately | `--install` only |
| Python | `3.12.x` | Project-local virtual environment | Python quality checks and verifier tests |
| Ruff | `0.17.6` | Project-local virtual environment | Python format and lint |
| pymaxlines | `0.7.0` | Project-local virtual environment | Python file and function limits |
| Pyright | `1.1.414` | Project-local npm install | Strict Python type checking |

Version sources are `.github/workflows/validate.yml` for the CI pins,
`.github/release/pyproject.toml` for Ruff and pymaxlines behavior, and
`.github/release/pyrightconfig.json` for strict Pyright settings. ShellCheck
archives and fixed SHA-256 digests come from the official
[v0.11.0 release](https://github.com/koalaman/shellcheck/releases/tag/v0.11.0)
and the cross-checked
[shellcheck-py packaging configuration](https://github.com/shellcheck-py/shellcheck-py/blob/main/setup.cfg).
The `.github/release/package.json` and `.github/release/package-lock.json`
exist only to pin the official Pyright npm package for this developer setup.
They are not product dependencies and do not enter the Go module, images, or
release archives.

The script never installs or changes Go, GolangCI-Lint, rumdl, GnuPG, Node.js,
npm, or uv. It reports the required version and stops when one is missing or
incompatible. ShellCheck is the exception: install mode provisions the pinned
official binary when no matching system copy exists. Go commands run with
`GOTOOLCHAIN=local`, so the check cannot download another Go toolchain.

## Optional tools

These are not checked or installed by `scripts/setup.sh`:

- Native TypeScript collector work needs Rust `1.100.1`, including rustfmt and
  Clippy, prepared separately. Ordinary Go work needs no Rust. See
  [native collector build](native-collector/BUILD.md).
- Website work needs its own Node and pnpm versions from
  `website/package.json`; follow the [website operations guide](../../website/docs/OPERATIONS.md)
  and run pnpm from `website/`.
- Release-only validation uses actionlint `1.7.12`, GoReleaser `2.20.3`,
  go-licenses `2.0.1`, and `gh`. Release keys, tokens, and publication
  credentials are never read. Follow [CI and release](CI_AND_RELEASE.md) and
  [release verification](RELEASE_VERIFICATION.md).

GnuPG is an ordinary local prerequisite because the release-verifier tests
create disposable signing keys. That is separate from the production signing
key used by the release workflow.

## Check mode

`scripts/setup.sh` and `scripts/setup.sh --check` verify command availability
and exact versions without fetching, installing, or replacing tools. The check:

- does not invoke `npm exec`, `npx`, `uvx`, or `uv tool run`;
- reads only the prepared checkout-local ShellCheck, Python, and npm
  environments, or matching system tools;
- verifies actual `--version` output for every pinned tool;
- does not run the quality gates themselves and does not write project state.

It exits nonzero and lists every failed requirement with the next action. The
check is safe to run offline and repeatedly. It does not edit shell startup
files or the `PATH`.

## Install mode

`scripts/setup.sh --install` first rechecks every external prerequisite. If one
is missing or incompatible, it stops before creating any project state.
ShellCheck is handled separately so a missing or wrong system copy can be
replaced by the pinned project-local binary.

It then prepares only these ignored areas:

1. ShellCheck `0.11.0` when no compatible system binary exists. It downloads
   the official archive for the host and version, verifies the fixed SHA-256
   digest, extracts only `shellcheck-v0.11.0/shellcheck`, verifies the binary's
   version, and moves it to `.venv-quality/shellcheck/0.11.0/shellcheck`.
   `curl`, `tar` with xz support, and `sha256sum` or `shasum` are required. A
   private temporary directory is removed on success or failure. The upstream
   release is mutable; the fixed digest pins archive bytes but is not an
   independent signature.
2. Pyright from the tracked `.github/release/package.json` and
   `.github/release/package-lock.json`. The files are copied into
   `.venv-quality/npm`, then installed with
   `npm ci --ignore-scripts --omit=optional --no-audit --no-fund` and a
   checkout-local npm cache. `npm ci` verifies the registry tarball integrity
   recorded in the lock.
3. Ruff and pymaxlines in `.venv-quality/python`, using uv `0.13.9` and
   a Python 3.12 interpreter. A host `python3.12` is used when available;
   otherwise uv installs a managed Python 3.12 under
   `.venv-quality/uv-python` with `--no-bin`, so no user or system
   executable is linked. Both tools are installed from exact wheel versions.

The install never uses `sudo`, global npm or pip, remote shell scripts, shell
startup changes, or `PATH` changes. It does not touch an existing unmanaged
installation outside `.venv-quality`.

The command is idempotent. Compatible state is verified and left untouched, so
a repeated install does not rerun `npm ci`, recreate the virtual environment, or
redownload tools. Because `npm ci` replaces its `node_modules`, venv creation
replaces its directory, and provisioning replaces no existing binary, install
runs each step only when the corresponding state path is absent or a matching
system tool can be reused. An existing incompatible path is reported instead of
overwritten.

## State, cleanup, and recovery

All project-local state is under `.venv-quality/`, which is ignored by
Git. The directory is a tool container, not itself a virtual environment; the
Python environment is `.venv-quality/python`.

Contents:

| Path | Contents |
| --- | --- |
| `shellcheck/0.11.0/` | Pinned ShellCheck binary when no matching system copy exists |
| `npm/` | Pyright package and copied manifest and lock |
| `python/` | Python 3.12 virtual environment with Ruff and pymaxlines |
| `npm-cache/`, `uv-cache/`, `uv-python/` | Install caches and any uv-managed Python |

Each checkout or worktree has its own state. Remove the whole directory to free
space or reset the environment:

```sh
rm -rf .venv-quality
```

Recovery rules:

- A wrong external tool version is not changed automatically. Install the
  pinned version with its official package manager, then rerun the check.
  ShellCheck is the exception: `--install` provisions the pinned binary when
  the system copy is missing or incompatible.
- If install reports incompatible project-local ShellCheck, remove only
  `.venv-quality/shellcheck/0.11.0` and rerun `--install`. Do not remove a
  user-level shellcheck binary.
- If the ShellCheck download, checksum, extraction, or version check fails,
  the private temporary files are removed and nothing is moved into state.
  Check network access and the `curl`, `tar`, and SHA-256 prerequisites.
- If install reports incompatible project state, remove only the reported
  directory and rerun `--install`. Do not remove a user-level tool installation.
- If `npm ci` or uv fails after creating a partial directory, remove that
  directory, confirm npm registry, PyPI, or Python download access, and retry.
  No global fallback is attempted.
- If uv is missing or not `0.13.9`, install that version separately. The script
  does not upgrade or downgrade uv.
- If host Python 3.12 is missing, install mode uses the bounded uv-managed
  interpreter under the ignored state directory. Install mode needs network
  access for that download.
- An unsupported host or architecture stops with an actionable error. Native
  Windows is unsupported. Use macOS, Linux, or a Linux environment.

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
go vet ./...
git ls-files -z '*.go' | xargs -0 -r gofmt -l
golangci-lint config verify
golangci-lint run
rumdl check .
rumdl fmt --check .
```

Python quality, using the prepared environment and
`.github/release/pyproject.toml`:

```sh
.venv-quality/python/bin/ruff format --check --config .github/release/pyproject.toml .github/release .
.venv-quality/python/bin/ruff check --no-cache --config .github/release/pyproject.toml .github/release .
.venv-quality/python/bin/pymaxlines --config .github/release/pyproject.toml .github/release .
```

Pyright, using the same nested strict project as CI:

```sh
node .venv-quality/npm/node_modules/pyright/index.js \
  --project .github/release \
  --pythonpath .venv-quality/python/bin/python \
  --warnings
```

Release-verifier tests, using the local Python 3.12 environment:

```sh
GOTOOLCHAIN=local go mod download
.venv-quality/python/bin/python .github/release/test_verify.py
```

### Native TypeScript collector (optional)

`scripts/setup.sh` neither installs nor checks Rust. Ordinary Go commands above do not inspect or
build native inputs. The following preparation is for TypeScript collector and integration work
only, using the pinned toolchain and already prepared locked dependencies described in
[native collector build](native-collector/BUILD.md).

Install the pinned toolchain explicitly when it is not already available. This network-enabled
developer action is not part of `scripts/setup.sh`:

```sh
rustup toolchain install 1.100.1 --component rustfmt --component clippy
```

Build the collector and the tagged development core from the repository root:

```sh
cd tools/typescript-collector
RUSTUP_AUTO_INSTALL=0 rustup run 1.100.1 cargo build --locked --offline --release --target-dir target
cd ../..
go build -tags valado_dev -o tools/typescript-collector/target/valado-dev ./cmd/valado
VALADO_DEVELOPMENT_CHECKOUT="$PWD" go test -tags valado_dev -count=1 ./test/integration/typescript/
```

The build command never installs a toolchain or component implicitly. Prepare locked dependency
sources separately before running the offline Cargo build. These outputs stay in the checkout. Do
not copy them into an XDG or Homebrew installed family.

Rebuild the collector after Rust source, lock, feature, profile or toolchain changes, and rebuild
the development core after Go wiring or contract changes. The opt-in suite prepares the exact fixed
outputs again before product invocations and stops on preparation failure; it never runs an older
local or installed fallback. Only the tagged development core reads `VALADO_DEVELOPMENT_CHECKOUT`,
and it cannot enroll or replay installed TypeScript hooks.

CI also uses `uvx`, the pinned Pyright action, and the `shell-quality` job's
preinstalled ShellCheck `0.11.0`. Those are CI mechanisms; the local setup uses
the same Ruff, pymaxlines, Pyright, and ShellCheck versions with the same
configuration files and discovery. The check command verifies availability and
versions, not the result of the quality gates.

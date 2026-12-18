# CI and release process

`validate.yml` validates pull requests only and coordinates reusable checks under
`.github/workflows/shared.*.yml`. `release.yml` maintains the version pull request, creates the
draft release and tag, builds and signs both artifact families, publishes only after every gate and
dispatches the Homebrew update. `shared.collector-typescript.yml` builds four unsigned collector
targets only for `release.yml`; `dispatch.homebrew-tap.yml` is the manual tap updater used by that
dispatch and maintainer retries. Branch protection, required checks, guard invocation and mandatory
invocation are consumer-configured; this automation does not assert current provider enforcement.

Grouped dependency updates ([`dependabot.yml`](../../.github/dependabot.yml)) cover GitHub Actions,
root Go, collector Cargo and Python quality uv. Weekly version updates group minor/patch changes.
Collector Cargo's first `oxc-family` group covers its seven direct Oxc crates across
major/minor/patch, excluding `oxc_resolver`. Other majors stay individual under each two-PR backlog
limit, not throughput or security cap. Security grouping is separate, outside that batch/limit,
enabling no security updates or provider settings changes. Pins are exact, native Pyrefly is
independent, assertions and notices fail closed. YAML checks cannot qualify hosted updater/uv runs.

## Validation workflow

`validate.yml` starts only on pull requests with `contents: read`, never on pushes to `main`. Its
first job always calls Markdown quality. `changes` depends on that gate and uses pinned
`dorny/paths-filter`, full history, no persisted credentials and `pull-requests: read` over the
complete cumulative PR file list, not only the latest pushed commit; filters stay inline. Other
callers depend on both Markdown quality and `changes` and pass required string language-version
inputs owned by the caller. Native default-success dependency gating admits them only after both
prerequisites succeed; failed or cancelled prerequisites skip them before setup. Each called
workflow reports a cheap successful no-op for unselected inputs and conditions only its selected
setup and checks. Failed Markdown starts no language setup, build or behavior tests.
Workflow/actionlint controls, `.gitattributes` and `.gitignore` select all language checks. Markdown
always runs, so deletions and non-Markdown changes cannot skip it. Renames include old and new
paths; missing scope outputs select conservatively, and unknown or at least 3,000 files select all
because the PR files API cannot report truncation.

| Check | Reusable workflow | Owned inputs beyond shared workflow/control changes |
| --- | --- | --- |
| Markdown quality | `shared.quality-markdown.yml` | Always; every tracked `.md` and `.mdx` file |
| Static quality | `shared.quality-static.yml` | Shell/config and workflow/Action metadata |
| Go quality | `shared.quality-go.yml` | Go/core/schema/module/workspace files, tests, Go examples, GolangCI config |
| Python quality | `shared.quality-python.yml` | Python source/stubs, support pyproject and uv lock |
| Go Action integration | `shared.integration-go-action.yml` | Core/module/schema inputs and policy-guard Action/support |
| Release verifier integration | `shared.integration-release-verifier.yml` | Core, collector, release support/config/cohort, installer, certificate, notices and generator config/template |
| Rust quality | `shared.quality-rust.yml` | Collector source/tests, Cargo/config/toolchain and formatting/lint inputs |
| TypeScript integration | `shared.integration-typescript.yml` | Core, collector, TS fixtures/examples and policy-guard Action/support |

Skipped jobs can satisfy required contexts; keep the PR trigger unfiltered. Native gating admits
dependent calls only when both upstream gates succeed, so the target ruleset must require all nine
Validate contexts, including Markdown quality and input detection, bound to GitHub Actions with
strict up-to-date checking; current settings are not asserted here. Authorized bypasses can still
merge without checks; static lint and local fixtures do not prove delivery or enforcement.
Token-created PR/tag/release events may not trigger workflows; do not assume release validation ran.

### Markdown quality

`Markdown quality` uses `ubuntu-26.04` without path selection. With caller-selected Python `3.12`
and rumdl `0.3.5`, it runs `check.py` over NUL-safe Git discovery of every tracked `.md`/`.mdx`
file, including website, translation, skill, example, notice and changelog inputs. The cap keeps
the 350-line ceiling, 300-line target, 0/1/2 exits and source-hash/UTF-8 semantics through rumdl's
pinned export protocol; `rumdl check`/`fmt` and checker tests follow, LSP stays distinct, and rumdl
owns width, formatting, MD057 links and MD051 anchors.

### Go quality

Caller-selected Go `1.27.4` runs formatting, build, vet, embedded-schema, GolangCI-Lint `2.15.0`,
full/race tests and example gates; workflow owns commands and pins. The collector test helper
compiles for lint without Rust or Python setup. The example's intended violation exits `1`, relaxed
policy exits `0`, and policy diff reports `equivalent: false`. After Markdown/detection, Go quality
reports a no-op only for a same-repository `pull_request` from `release-please--branches--main` by
`github-actions[bot]`; human/fork PRs gain no exception, reruns retain the initial actor, this
narrows noise not security, and owners review release diffs/schema output. Other checks have no
identity exception.

### Static quality

`Static quality` uses `ubuntu-26.04`. Shell inputs verify ShellCheck `0.11.0` and check all tracked
shell files with NUL-safe discovery. Workflow inputs use SHA-pinned `eifinger/actionlint-action`
with actionlint `1.7.12` and Linux/amd64 archive SHA-256; it validates checksums, checks every
workflow, needs no token and asserts its version. No Python/Go/Rust setup.

### Python quality

Caller-selected Python `3.12` and uv `0.13.9` run `uv sync --locked --no-build --python` from
`ci/uv.lock` into an owned environment. Ruff, Pylint, pymaxlines and Pyrefly use
`ci/pyproject.toml` over `policy-guard`, `release` and `markdown`; Pyrefly SHA-256 is verified with
strict diagnostics/limits. No Go/Rust/GPG setup or Action/release fixture runs.

### Integration jobs

`Go Action integration` prepares Python `3.12`, Go `1.27.4` and modules and runs
`test_policy_guard.py` with a test-owned installer, no Rust or GPG. `Release verifier integration`
prepares Rust `1.100.1`, rust-docs, cargo-about `0.9.3` and real notices with empty warning stderr,
then runs `test_verify.py` with install/signing/Git fixtures. Local fixtures do not prove release
or provider behavior.

### TypeScript collector gates

`Rust quality` prepares Rust `1.100.1` with rustfmt/Clippy and locked dependencies in owned Cargo
home, enforces the [300-physical-line cap](COLLECTORS.md#quality), runs formatting, check, warnings-
denied Clippy, tests and release build; Go-only changes do not select it. `TypeScript integration`
prepares Go `1.27.4`, Python `3.12`, Rust `1.100.1` and locked dependencies, builds ordinary
core/collector and runs the `integration` suite with explicit core/collector/lock/source paths plus
Action agreement via `VALADO_TEST_TS_COLLECTOR`. Both take caller inputs, set `RUSTUP_TOOLCHAIN`,
and use [prepared commands](COLLECTORS.md#prepared-product-checks) with no hidden build, installed
fallback or missing-input skip; Go stays Rust-independent.

## Release workflow

`release.yml` runs on `main` pushes with `contents: read`. Each job requests only the write scope
its operation needs and no job expands beyond it. Concurrency is scoped to the pushed ref and does
not cancel a running release; a newly queued run waits, though GitHub may retain only the newest
pending run.

| Job | Purpose | Job permissions | Environment |
| --- | --- | --- | --- |
| `release-please` | Maintain the version pull request, create the draft release and tag, require SHA equality, and resolve the empty draft ID | `contents: write`, `issues: write`, `pull-requests: write` | none |
| `typescript-build` | Call the reusable collector workflow to build, package and retain one unsigned archive per declared target | `contents: read` | none |
| `build` | Verify tag and SHA, build and sign core, verify the four collector IDs, assemble, sign and verify both families, and retain one release | `contents: read` | `release`, `deployment: false` |
| `publish` | Download the retained release by ID, verify both families and the empty draft, upload once, verify, and publish | `contents: write` | none |
| `dispatch-homebrew` | Require a canonical tag and dispatch the Homebrew workflow with a scoped App token | `contents: read` | none |

Only `build` references the `release` environment and its GPG secrets. The environment has no
implied reviewer gate; the owner must verify its ref policy before activation. Referencing it does
not prove protection or workflow trust; dispatch and tap use the repository App instead.

### Release Please

The manifest tracks one Go root release cohort and records the latest release.
`release-please-config.json` sets `release-type: go`, no component prefix, `v` tags, `draft: true`
and `force-tag-creation: true`; `initial-version: 0.1.0` avoids claiming an earlier one.
Conventional Commits drive SemVer: before `1.0.0` a breaking change proposes `1.0.0` unless the
owner adopts a pre-1.0 policy, and no `release-as` override exists. Non-breaking `chore`, `docs`,
`style`, `refactor`, `test`, `build` and `ci` commits do not release; no force-release workaround.
Root `extra-files` update the private collector `Cargo.toml` and matching `Cargo.lock` root entry;
the crate stays `publish = false`. The same cohort owns release-pinned schema modelines, and a
JSONPath matching nothing only warns upstream, so the pre-signing cohort gate fails closed.

The action creates a draft and public tag only after a release pull request merges. The draft is not
published. The tag is visible during build, signing, upload and failure. `sha` is create-release
response `target_commitish`, not an independently resolved merge commit, so it must equal this
push's `github.sha` before any downstream build or sign. The write-capable job then checks exact
`git ls-remote` `refs/tags/<tag>` and peeled `refs/tags/<tag>^{}` resolving to that SHA, a unique
numeric draft with no assets, a matching release target, and the captured
`GET repos/{owner}/{repo}/commits/<retained_SHA>` response. Draft lookup stays here because the job
holds the write-capable token. Qualify the actual token type and permissions against a known draft
before relying on visibility. A listing absence or 404 from a read-only installation or checker
`GITHUB_TOKEN` is not proof that no draft exists. An older release pull request after a newer push,
or any SHA, tag or draft mismatch, stops after draft/tag creation; missing, duplicated, published or
unclear identity also stops. Do not assume repair, or silently create or delete another draft.
release-please does not open a new release pull request while a merged one has the pending label and
no tag; resolve that manually without an automated workaround.

### Build and sign

`build` is reached only after output SHA equality. It verifies `HEAD`, the peeled tag, a clean
tree, and tag/Cargo/Cargo.lock version agreement. The read-only `verify.py cohort` gate runs
before the GPG home or key import, so a mismatch stops before signing.

`typescript-build` calls `shared.collector-typescript.yml` with the released SHA, tag, Python `3.12`
and Rust `1.100.1` as required string inputs, `contents: read` and no secret inheritance. The called
workflow is read-only: it receives no signing secrets, has no release environment and no write
token. Its fixed matrix is:

| Target | Runner | Rust triple |
| --- | --- | --- |
| `darwin_amd64` | `macos-26-intel` | `x86_64-apple-darwin` |
| `darwin_arm64` | `macos-26` | `aarch64-apple-darwin` |
| `linux_amd64` | `ubuntu-24.04` | `x86_64-unknown-linux-gnu` |
| `linux_arm64` | `ubuntu-24.04-arm` | `aarch64-unknown-linux-gnu` |

Each leg installs Python `3.12`, Rust `1.100.1` with `rust-docs`, and cargo-about `0.9.3` via
`cargo install --locked --features cli --root <owned>`, fetches locked dependencies, generates
target-scoped notices with `cargo-about -L warn generate --locked --fail --target <triple>` from
committed `about.toml`/`about.hbs`, requires empty warning stderr, builds with
`cargo build --locked --offline --release --target <triple>`, and packages an unsigned archive via
`typescript_release.py package` from trusted binary, notices, source and rust-docs paths without
fetching, executing, signing or repairing. Trusted `push` `main` matches `inputs.sha` use the
selected-Rust cache; signer/other use none, cache steps clean root outputs, and each emits four
target-keyed numeric outputs, not one shared upload expression. The central job requires four
nonempty IDs and downloads those explicit IDs. `typescript_release.py manifest` verifies each
archive's closure, profile, build provenance, notice content, target, source SHA and Cargo digests,
requires shared source/lock/toolchain/feature identity, copies bytes as-is, and writes
`TYPESCRIPT_SHA256SUMS`. Missing inputs fail closed and reruns must re-establish the complete set.
`VALADO_GPG_SIGNING_KEY` imports into an isolated `GNUPGHOME` with the pinned action; the gate
verifies primary/signing-subkey variables, public key digest, fingerprint, subkey binding and
imported secret subkey, rejecting a matching secret alone. Only release-time Go `1.27.4`, GoReleaser
`2.20.3`, go-licenses `2.0.1`, cargo-about `0.9.3` are provisioned, none ship. GoReleaser runs
`release --skip=publish` with the checked-out tag and SHA; the workflow uploads.
Signing uses the full intended subkey fingerprint with `!`. The passphrase is not an argument or
environment value, and `SHA256SUMS.sig` is verified against the repository certificate. Core and
TypeScript closures and gates are in [RELEASE_VERIFICATION.md](RELEASE_VERIFICATION.md). After the
TypeScript closure and source gate, the job signs `TYPESCRIPT_SHA256SUMS` and verifies both
families. The retained directory has `core/` and `typescript/` with twelve asset names, one
attempt-suffixed artifact, no overwrite, 30-day retention; `publish` downloads that same-run ID.

### Publish

`publish` has no environment or GPG secret access. It downloads the retained artifact by numeric ID
and verifies both families again. Before upload it requires exactly one draft for the tag, no
published release, expected numeric draft ID and release SHA, remote tag at that SHA and no assets.
It invokes one direct `gh release upload` without `--clobber` over both verified directories, then
re-fetches the release identity and complete paginated asset list and requires exactly the twelve
expected names, each `uploaded` with a non-null SHA-256 digest matching the local release. It
rechecks both signatures, the tag and the draft identity. Only then does it publish with a numeric
REST release-ID update. Publication does not create, replace or delete assets. A final read
verifies published identity/assets and requires refreshed `immutable: true`. Upload and publication
are separate remote operations with no transaction across them.

### Homebrew dispatch and tap

`dispatch-homebrew` runs after publication, requires strict `vX.Y.Z`, mints an Actions-write App
token scoped to `soulcodex/valado`, and dispatches `dispatch.homebrew-tap.yml` on `main` as
acceptance only. `dispatch.homebrew-tap.yml` must be on the default branch, uses one non-cancelling
group, and rechecks supersession before any tap write. It downloads the twelve published assets once
with the read-only `GITHUB_TOKEN`, partitions core and TypeScript directories, and rejects unknown
or leftover files. `verify.py published --bundle <core> --typescript-family <typescript>` keeps
exact twelve-asset remote matching, tag/source binding, refreshed `immutable: true` and
independently signed six-file families; it never uses retained artifacts or builds, signs, retags or
republishes.

`homebrew_tap.py` renders one formula per invocation: `--formula valado` (default core) and
`--formula valado-typescript` from their six-file families, keeping canonical URL order,
identical-byte idempotency, same-version conflict/downgrade rejection, regular-file/symlink refusal
and atomic writes. Signature authentication stays before either render with no second GPG path. The
workflow validates both candidates with `brew style`, `brew trust` and
`brew audit --strict --os=all --arch=all` under canonical local `soulcodex/tap` identity without
reusing or deleting a pre-existing tap path, creates one commit whose nonempty change set is a
subset of exactly `Formula/valado.rb` and `Formula/valado-typescript.rb`, and compares both files
with committed bytes.

`dispatch.homebrew-tap.yml` then creates deterministic `valado-release-<tag>` branch and pushes only
that branch without force. It finds one App-authored PR by head and base across all states, refusing
ambiguity, closed-unmerged, or wrong repository/base/ref/head/author/title/body evidence. A matching
open PR is reused only when branch head equals PR head and both head formulas equal the fresh
validated render; existing branch without matching PR fails instead of being overwritten. Matching
merged state and identical current formulas are no-ops. New PRs carry release tag, source SHA and
run URL audit lines; titles and labels never authorize merge. Before merge, the workflow re-reads
tap main formulas and latest published releases, reapplies same-version/no-downgrade checks, and
validates PR detail, paginated cumulative paths (nonempty subset of the two Valado formulas, no
renames/deletions/duplicates), branch head and both head formula blobs. Unrelated tap-main formula
changes stay allowed and native squash preserves them; no tap-wide base equality is required. Direct
`PUT .../pulls/{n}/merge` uses `merge_method: squash` with admitted expected head `sha`, no
admin/queue/auto-merge/main fallback. A merged response with squash commit and closed-PR plus
formula-blob readback is required; validators use captures.

`Formula/valado-typescript.rb` depends on `soulcodex/tap/valado` and installs the verified archive
root under `libexec`. It links no collector into `bin`, adds no Node/Python/Rust runtime dependency,
and its test writes its explicit policy once, then drives `check` via
`dep("valado").opt_bin/"valado"`. A same-tap core dependency does not pin an exact version and Go
rejects an incompatible installed release. Candidate validation never installs either formula or
runs the test block; installation checks below own selected-platform evidence.

The tap App token is scoped to `soulcodex/homebrew-tap` with Contents write and Pull requests write
only; dispatch keeps its separate Valado Actions-write token. The workflow reads
`VALADO_AUTOMATION_APP_CLIENT_ID`/`VALADO_AUTOMATION_APP_PRIVATE_KEY` from repository Actions
variable/secret and never prints or persists them. Installation must grant the requested
permissions, and actual App PR-only bypass/disjoint-update behavior must be qualified before
activation. Validators consume captured files and make no provider calls.

Both formulas point at source release URLs. Verify visibility and entitlement for intended users
before launch and do not infer them. Homebrew owns keg installation, upgrade and removal; Valado
only reads the private family, and `opt` paths/pins do not guarantee durable rollback.

### Installation checks

`dispatch.installation-verification.yml` runs after successful `Homebrew tap` completion on `main`
or read-only `workflow_dispatch`, never Validate/PRs (Release Please included), with
`contents: read` and no secrets/App token/release environment/upstream artifacts/caches; failures
stay visible and block neither publisher. Merge before events; earlier taps are not backfilled.
Resolve records newest stable tag, SHA, release ID and immutable identity via `homebrew_release.py`
currency and `verify.py published`. Runners run tag-pinned public core-only/TypeScript cURL
installs, stock Homebrew of both trusted formulas, recorded tap commit and real `brew test` blocks,
and Go/TypeScript/TSX installed journeys matching `--version`, reporting mismatch. `macos-26-intel`
and `ubuntu-24.04` cover Intel macOS and Linux AMD64 only, not ARM64. Local checks do not prove
hosted installation. On failure inspect identity, rerun manual verification, or fix via
PR/release; no rebuild, rollback, auto-retry or repair loop.

### Failure, retry and cleanup

A failure before artifact retention needs investigation. A rerun builds a new bundle. Never treat
rebuilt bytes as the original retained artifact. If the artifact was uploaded and `build` failed,
inspect before rebuilding. A failed upload normally leaves a draft; a failed or timed-out publish
may have published. Inspect before retrying. Retry an unpublished release by rerunning only the
failed `publish` job, after the owner inspected the draft and, when authorized, cleared its assets.
Artifact and release IDs must still exist; concurrency and empty-draft gates fail closed if assets
remain or the release is published. Do not re-run all jobs: it does not guarantee the original
artifact, and a partial collector rerun may not persist keyed IDs. Require the complete set and
never borrow a guessed or pattern-matched archive. No automatic reconciliation, deletion, re-signing
or rebuilding: a partial upload, missing or expired artifact, missing draft ID, ambiguous upload or
publish result, or mismatched identity is a stop condition.

A tap failure does not change the release. Retry the same admitted immutable published tag:

```sh
gh workflow run dispatch.homebrew-tap.yml \
  --repo soulcodex/valado \
  --ref main \
  --field tag=vX.Y.Z
```

The tag must identify the published stable release. A rerun re-reads tap main, release currency and
the owned branch/PR: it reuses a matching open PR, accepts a matching merged no-op, and fails on
closed-unmerged, mismatched or ambiguous evidence. Failed/open PRs remain inspectable. Do not rerun
release-please/build/publish, rebuild/replace assets, force-push, delete/recreate tags or rewrite
tap history. Merge timeouts/ambiguous results stop without automatic retry or rollback; inspect
current PR state before another run. Immutable release tags cannot be reused after deletion. GitHub
requires workflow-modification authorization when the release target's workflow tree differs from
the default branch; `GITHUB_TOKEN` cannot receive it. Keep `main` free of workflow changes between
draft/tag creation and publication.

### Trust boundary

Only `SHA256SUMS` and `TYPESCRIPT_SHA256SUMS` are signed. There is no signed tag or source commit.
The owner-confirmed primary fingerprint and cryptographically verified subkey binding are the trust
anchor. The repository key and self-signature do not substitute for an independent primary channel.
A recipient must establish the full primary fingerprint, confirm the subkey binding, verify the
detached signature over the checksum file, check an archive against it, and inspect the bundle.
Details are in [RELEASE_VERIFICATION.md](RELEASE_VERIFICATION.md). No local test proves hosted
delivery, environment access, GPG import/cleanup, cache restore, reuse, save, upload, races or
publication. See [Release Please](#release-please).

### Schema URL updates

A release pull request updates the release-pinned schema URL in
`internal/application/init/init.go`, `test/integration/cli/init_test.go`, the Go and TypeScript
example manifests (including issue-board), `docs/dev/ARCHITECTURE.md`, and the English and Spanish
policy references. The `init` marker stays in a Go comment outside the raw string, so generated
YAML keeps the exact first-line modeline and no marker. Example YAML uses inline comment markers
and Markdown uses block markers outside fenced code. The checked-in reference targets the release
tag, so its URL can return 404 until the release run reaches tag creation. Merge a release pull
request only after the trust anchor is satisfied and the owner is ready; a failed or delayed tag
extends the gap until completion or revert.

## Local validation

Run the repository gates from a clean checkout. Authoritative commands, ordering and pins are in
[`validate.yml`](../../.github/workflows/validate.yml), [setup](LOCAL_QUALITY_SETUP.md) and
[style guide](CODE_STYLE_AND_GUIDES.md). Snapshot, bundle and recipient commands are in
[release verification](RELEASE_VERIFICATION.md); CLI black-box tests are truth for intentional
example assertions.

## Workflow validation

actionlint `1.7.12` proves static syntax and expression consistency for every workflow, not event
delivery, approvals, check conclusions or release-please API behavior. Local validation uses host
`1.7.12`; CI uses the SHA-pinned action described above. Do not run the Linux archive directly on
macOS. The pin predates `ubuntu-26.04`; remove the declaration in
[`.github/actionlint.yaml`](../../.github/actionlint.yaml) once the pin knows the label.

Versions are pinned in workflows, `LOCAL_QUALITY_SETUP.md` and release config. Action updates need a
reviewed commit-SHA change, not a floating tag. Request only needed permissions and scopes.

# CI and release process

Valado has four workflows. `validate.yml` validates pull requests and pushes to `main`.
`release.yml` maintains the version pull request, creates the draft release and tag, builds and
signs both artifact families, publishes only after every gate, and dispatches the Homebrew update.
`collector-typescript.yml` is the reusable workflow that builds the four unsigned collector targets,
called only by `release.yml`. `homebrew-tap.yml` is the manually dispatchable tap updater used by
that dispatch and by maintainer retries. Branch protection, required checks and mandatory invocation
are consumer-configured. This automation does not assert current provider enforcement.

## Validation workflow

`validate.yml` starts on every pull request and `main` push with `contents: read`. Its single
`Detect validation inputs` job uses pinned `dorny/paths-filter`, full history, no persisted
credentials and `pull-requests: read`. PRs use the cumulative file list. Main pushes use the
previous tip, including every commit in the push. The default base/ref also handles an initial
zero-SHA push.

Each existing check runs only for its inputs or conservative all-selection. Filters stay inline in
this workflow. Shared Go/module/schema inputs select their Go-dependent consumers, not Rust-only
quality. Collector inputs select Rust and TypeScript/release consumers. The main scopes are:

| Check | Owned inputs beyond shared workflow/control changes |
| --- | --- |
| Go quality | Go/core/schema/module/workspace files, tests, Go examples, GolangCI config |
| Python quality | Python source/stubs, support pyproject and uv lock |
| Go Action integration | Core/module/schema inputs and policy-guard Action/support |
| Release verifier integration | Core, collector, release support/config/cohort, installer, certificate and notices |
| Rust quality | Collector source/tests, Cargo/config/toolchain and formatting/lint inputs |
| TypeScript integration | Core, collector, TS fixtures/examples and policy-guard Action/support |
| Static quality | Shell/config, Markdown/checker/config and workflow/Action metadata |

Workflow/actionlint controls, `.gitattributes` and `.gitignore` select all checks. Every deletion
selects Markdown because a non-Markdown target may have incoming links. Renames include the old
and new paths. Missing scope outputs select conservatively. Unknown or at least 3,000 files select
all because the PR files API cannot report truncation. A push missing `before` fails detection.
Every gated job runs and fails before setup when detection fails, rather than skipping successfully.
The narrow Go bot exception below applies only after successful detection.

A skipped job is successful for required-check purposes. A path-filtered workflow can leave checks
pending, so the top-level event triggers remain unfiltered. Consumers still own mandatory guard
invocation, protected controls and required checks. Neither static lint nor local fixture evidence
proves real PR/push delivery, routing, approvals or enforcement. Token-created PR/tag/release events
may not trigger other workflows, so do not assume a release PR validation ran.

### Go quality

Go `1.27.4` runs formatting, build, vet, embedded-schema, GolangCI-Lint `2.15.0`, full/race tests
and the Go example gates. The collector test helper is compiled for lint, without Rust or Python
setup. The example's intended violation exits `1`, relaxed policy exits `0`, and policy diff reports
`equivalent: false`. Commands and pins remain authoritative in the workflow.

Selected Go quality is skipped only for a same-repository `pull_request` from
`release-please--branches--main`, with author and triggering actor `github-actions[bot]`. Human/fork
PRs do not get this exception, and reruns retain the initial actor. This narrows noise, not
security. Owners still review release diffs/schema output. Other checks have no identity exception.

### Static quality

`Static quality` uses `ubuntu-26.04`. Selected Shell inputs verify preinstalled ShellCheck `0.11.0`
and check all tracked shell files with NUL-safe discovery. Selected Markdown inputs install rumdl
`0.3.5`, run check/format, and prepare Python `3.12` for the physical-line checker and its tests.
Selected workflow inputs verify the pinned actionlint `1.7.12` archive/version and lint all four
workflows. Unselected tool setup and checks are skipped. This job has no Go or Rust setup.

### Python quality

Python `3.12` and uv `0.13.9` synchronize `.github/support/uv.lock` with
`uv sync --locked --no-build` into an owned runner environment. Ruff, Pylint, pymaxlines and native
Pyrefly use the shared `.github/support/pyproject.toml`. Discovery covers `policy-guard`, `release`
and `markdown` support. The configuration owns strict diagnostics and limits, and Pyrefly's archive
SHA-256 is verified. This job sets up no Go, Rust or GPG and runs no Action/release behavior
fixture.

### Integration jobs

`Go Action integration` prepares Python `3.12`, Go `1.27.4` and modules, then runs
`test_policy_guard.py` with a test-owned installer, without Rust or GPG. `Release verifier
integration` also prepares Rust `1.100.1` with `rust-docs` and runner GPG, then runs the full
`test_verify.py` suite, including its cross-language installation, signing and Git fixtures.
Local/CI fixture success is not proof of a real release event, acquisition or provider behavior.

### TypeScript collector gates

`Rust quality` prepares Rust `1.100.1` with rustfmt/Clippy and locked dependencies in an owned Cargo
home. It enforces the [300-physical-line cap](COLLECTORS.md#quality) and runs formatting, check,
warnings-denied Clippy, tests and release build. Go-only source changes do not select this job.

`TypeScript integration` prepares Go `1.27.4`, Python `3.12`, Rust `1.100.1` and locked
dependencies, builds an ordinary core/collector and runs the `integration` suite with four explicit
prepared core/collector/lock/source paths. It also checks Action agreement with
`VALADO_TEST_TS_COLLECTOR`. The [prepared product commands](COLLECTORS.md#prepared-product-checks)
have no hidden build, installed fallback or missing-input skip. Ordinary Go remains
Rust-independent.

## Release workflow

`release.yml` runs on `main` pushes. Workflow permissions are `contents: read`. Each job
requests only the write scope its operation needs, and no job expands beyond that. Concurrency is
scoped to the pushed ref and does not cancel a running release. A newly queued run waits, though
GitHub may retain only the most recent pending run.

| Job | Purpose | Job permissions | Environment |
| --- | --- | --- | --- |
| `release-please` | Maintain the version pull request, create the draft release and tag, require SHA equality, and resolve the empty draft ID | `contents: write`, `issues: write`, `pull-requests: write` | none |
| `typescript-build` | Call the reusable collector workflow to build, package and retain one unsigned archive per declared target | `contents: read` | none |
| `build` | Verify tag and SHA, build and sign core, verify the four collector IDs, assemble, sign and verify both families, and retain one release | `contents: read` | `release`, `deployment: false` |
| `publish` | Download the retained release by ID, verify both families and the empty draft, upload once, verify, and publish | `contents: write` | none |
| `dispatch-homebrew` | Require a canonical tag and dispatch the Homebrew workflow with a scoped App token | `contents: read` | none |

Only `build` references the `release` environment and its GPG secrets. The environment has no
implied reviewer gate. The owner must verify its ref policy before activation. Referencing the
environment does not prove protection or workflow trust. `dispatch-homebrew` and the tap workflow
use the repository App, not the release environment.

### Release Please

The manifest tracks one Go root release cohort. `release-please-config.json` sets `release-type:
go`, no component prefix, `v` tags, `draft: true` and `force-tag-creation: true`. The manifest
records the latest release and `initial-version: 0.1.0` avoids claiming an earlier one.
Conventional Commits drive SemVer. Before `1.0.0` a breaking change proposes `1.0.0` unless the
owner adopts a pre-1.0 policy, and no `release-as` override exists. Non-breaking `chore`, `docs`,
`style`, `refactor`, `test`, `build` and `ci` commits do not release, and no force-release
workaround exists.

Root `extra-files` update the private collector `Cargo.toml` and matching `Cargo.lock` root entry.
The crate stays `publish = false`. The same cohort owns the release-pinned schema modelines, and a
JSONPath that matches nothing only warns upstream, so the pre-signing cohort gate fails instead of
accepting a silent no-match.

The action creates a draft and public tag only after a release pull request merges. The draft is
not published. The tag is visible during build, signing, upload and failure. `sha` is
create-release response `target_commitish`, not an independently resolved merge commit, so it must
equal this push's `github.sha` before any downstream build or sign. The write-capable job then
checks exact `git ls-remote` `refs/tags/<tag>` and peeled `refs/tags/<tag>^{}` resolving to that
SHA, a unique numeric draft with no assets, a matching release target, and the captured `GET
repos/{owner}/{repo}/commits/<retained_SHA>` response. Draft lookup stays here because the job
holds the write-capable token. Qualify the actual token type and permissions against a known draft
before relying on visibility. A listing absence or 404 from a read-only installation or checker
`GITHUB_TOKEN` is not proof that no draft exists.

An older release pull request after a newer push, or any SHA, tag or draft mismatch, stops after
draft/tag creation. Missing, duplicated, published or unclear identity also stops. Do not assume
repair, or silently create or delete another draft. release-please does not open a new release pull
request while a merged one has the pending label and no tag. Resolve that manually, without an
automated workaround.

### Build and sign

`build` is reached only after output SHA equality. It verifies `HEAD`, the peeled tag, a clean
tree, and tag/Cargo/Cargo.lock version agreement. The read-only `verify.py cohort` gate runs
before the GPG home or key import, so a mismatch stops before signing.

`typescript-build` calls `collector-typescript.yml` with the released SHA and tag as required string
inputs, `contents: read` and no secret inheritance. The called workflow is read-only: it receives no
signing secrets, has no release environment and no write token. Its fixed matrix is:

| Target | Runner | Rust triple |
| --- | --- | --- |
| `darwin_amd64` | `macos-26-intel` | `x86_64-apple-darwin` |
| `darwin_arm64` | `macos-26` | `aarch64-apple-darwin` |
| `linux_amd64` | `ubuntu-24.04` | `x86_64-unknown-linux-gnu` |
| `linux_arm64` | `ubuntu-24.04-arm` | `aarch64-unknown-linux-gnu` |

Each leg installs Python `3.12` and Rust `1.100.1` with `rust-docs`, fetches locked dependencies,
prepares the pinned Oxc and Node supplier files, and resolves offline metadata for its triple. It
builds with `rustup run 1.100.1 cargo build --locked --offline --release --target <triple>` and
packages one unsigned archive with `typescript_release.py package`. The packager consumes trusted
binary, metadata, source, supplier texts and rust-docs data and never fetches, executes, signs or
repairs. Each leg emits only its target key and numeric artifact ID. The called workflow maps the
four target-keyed job outputs to its workflow outputs, never one shared upload expression.

The central job requires four nonempty IDs and downloads those explicit IDs. `typescript_release.py
manifest` verifies each archive's closure, profile, provenance, supplier inventory, target, source
SHA and Cargo digests, requires one shared source/lock/toolchain/feature identity, copies the bytes
unchanged, and writes `TYPESCRIPT_SHA256SUMS`. Missing inputs fail closed, and a rerun must
re-establish the complete set. `VALADO_GPG_SIGNING_KEY` is imported into an isolated `GNUPGHOME`
with the pinned action. The gate verifies the primary and signing-subkey variables, public
certificate digest and fingerprint, subkey binding and imported secret subkey, so a matching
secret alone is not accepted. Only release-time Go `1.27.4`, GoReleaser `2.20.3` and go-licenses
`2.0.1` are provisioned, and none enters the module, images or archives.

GoReleaser runs `release --skip=publish` with the checked-out tag and SHA. The workflow uploads.
Signing uses the full intended subkey fingerprint with `!`. The passphrase is not an argument or
environment value, and `SHA256SUMS.sig` is verified against the repository certificate. Core and
TypeScript closures and gates are in [RELEASE_VERIFICATION.md](RELEASE_VERIFICATION.md). After the
TypeScript closure and source gate, the job signs `TYPESCRIPT_SHA256SUMS` and verifies both
families. The retained directory has `core/` and `typescript/` with exactly twelve asset names, one
attempt-suffixed artifact, no overwrite and 30-day retention. `publish` downloads that exact numeric
artifact ID from the same run.

### Publish

`publish` has no environment and no GPG secret access. It downloads the retained artifact by
numeric ID and verifies both families again. Before upload it requires exactly one draft for the
tag and no published release for it, the expected numeric draft ID and release SHA, the remote tag
resolving to that SHA, and no release assets at all.

It invokes one direct `gh release upload` without `--clobber` over both verified directories, then
re-fetches the release identity and complete paginated asset list and requires exactly the twelve
expected names, each `uploaded` with a non-null SHA-256 digest matching the local release. It
rechecks both signatures, the tag and the draft identity. Only then does it publish with a numeric
REST release-ID update. Publication does not create, replace or delete assets. A final read
verifies the published release and asset set and requires the refreshed release response's
`immutable` field to be exactly boolean `true`. A false, missing or nonboolean field stops the
publish job before Homebrew dispatch. Upload and publication are separate remote operations with
no transaction across them.

Repository immutable releases must be enabled before creating a release draft. The draft stays
editable while all assets are attached. Publication locks the assets and associated tag, regardless
of whether the release is marked latest. Titles and release notes remain editable. GitHub's
automatic release attestation is separate from uploaded assets, so the twelve-asset gate stays
unchanged. The workflow token needs no additional scope for this setting or attestation: the owner
confirms the repository setting, and the workflow verifies the resulting release state.

### Homebrew dispatch and tap

`dispatch-homebrew` runs after publication, requires strict `vX.Y.Z`, mints an Actions-write App
token scoped to `soulcodex/valado`, and dispatches `homebrew-tap.yml` on `main`. Acceptance only.

`homebrew-tap.yml` must be on the default branch, uses one non-cancelling group, and rechecks
supersession before any tap write. It downloads the twelve published assets once with the read-only
`GITHUB_TOKEN`, partitions core and TypeScript directories, and rejects unknown or leftover files.
`verify.py published --bundle <core> --typescript-family <typescript>` keeps exact twelve-asset
remote matching, tag/source binding, refreshed `immutable: true` admission and independently signed
six-file families. Mutable historical releases cannot pass this gate. It never uses the retained
artifact or builds, signs, retags or republishes.

`homebrew_tap.py` renders one formula per invocation: `--formula valado` (default core) and
`--formula valado-typescript` from their six-file families. It keeps canonical URL order,
identical-byte idempotency, same-version conflict and downgrade rejection, regular-file/symlink
refusal and atomic writes. Signature authentication stays before either render with no second GPG
path. The workflow validates both candidates with `brew style`, `brew trust` and
`brew audit --strict --os=all --arch=all` under the canonical local `soulcodex/tap` identity without
reusing or deleting a pre-existing tap path, creates one commit whose nonempty change set is a
subset of exactly `Formula/valado.rb` and `Formula/valado-typescript.rb`, and compares both files
with their committed bytes.

`homebrew-tap.yml` then creates a deterministic `valado-release-<tag>` branch and pushes only that
branch without force. It finds one App-authored PR by head and base across all states, refusing
ambiguity, closed-unmerged, or wrong repository/base/ref/head/author/title/body evidence. A matching
open PR is reused only when branch head equals PR head and both head formulas equal the fresh
validated render. An existing branch without a matching PR fails instead of being overwritten.
Matching merged state and identical current formulas are no-ops. New PRs carry release tag, source
SHA and run URL audit lines. Titles and labels never authorize merge.

Before merge, the workflow re-reads tap main formulas and latest published releases, reapplies
same-version/no-downgrade checks, and validates PR detail, paginated cumulative paths (nonempty
subset of the two Valado formulas, no renames/deletions/duplicates), branch head and both head
formula blobs. Unrelated tap-main formula changes stay allowed and native squash preserves them. No
tap-wide base equality is required. Direct `PUT .../pulls/{n}/merge` uses `merge_method: squash`
with the admitted expected head `sha`, no admin/queue/auto-merge/main fallback. A merged response
with squash commit and closed-PR plus formula-blob readback are required. Validators use captures.

`Formula/valado-typescript.rb` depends on `soulcodex/tap/valado` and installs the verified archive
root under `libexec`. It links no collector into `bin`, adds no Node/Python/Rust runtime dependency,
and its test drives TypeScript `init`/`check` via `dep("valado").opt_bin/"valado"`. A same-tap core
dependency does not pin an exact version. Go rejects an incompatible installed release. Candidate
validation never installs either formula or runs the test block, and does not qualify native macOS.

The tap App token is scoped to `soulcodex/homebrew-tap` with Contents write and Pull requests write
only. Dispatch keeps its separate Valado Actions-write token. The workflow reads
`VALADO_AUTOMATION_APP_CLIENT_ID`/`VALADO_AUTOMATION_APP_PRIVATE_KEY` from repository Actions
variable/secret and never prints or persists them. Installation must grant the requested
permissions, and actual App PR-only bypass/disjoint-update behavior must be qualified before
activation. Validators consume captured files and make no provider calls.

Both formulas point at source release URLs. Verify visibility and entitlement for intended users
before launch and do not infer them here. Homebrew owns keg installation, upgrade and removal, and
Valado only reads the private family. `opt` paths and pins do not guarantee durable rollback.

### Failure, retry and cleanup

A failure before artifact retention needs investigation. A rerun builds a new bundle. Never treat
rebuilt bytes as the original retained artifact. If the artifact was uploaded and `build` failed,
inspect before rebuilding.

A failed upload normally leaves a draft. A failed or timed-out publish may have published. Inspect
before retrying. Retry an unpublished release by rerunning only the failed `publish` job, after the
owner inspected the draft and, when authorized, cleared its assets. The artifact and release IDs
must still exist. Concurrency and empty-draft gates fail closed if assets remain or the release is
published. Do not re-run all jobs: it does not guarantee the original artifact, and a partial
collector rerun may not persist keyed IDs. Require the complete set and never borrow a guessed or
pattern-matched archive. No automatic reconciliation, deletion, re-signing or rebuilding. A
partial upload, missing or expired artifact, missing draft ID, ambiguous upload or publish result,
or mismatched identity is a stop condition.

A failed or timed-out publication must be resolved by reading the exact retained release ID. If it
is already published and immutable, verify its contents instead of rerunning upload or publication.
A wrong or missing published asset requires a new version. Never delete an immutable release to
reuse its tag: GitHub permanently reserves that tag name. Disabling repository immutability does
not unlock releases already published immutable.

A tap failure does not change the release. Retry the same admitted immutable published tag:

```sh
gh workflow run homebrew-tap.yml \
  --repo soulcodex/valado \
  --ref main \
  --field tag=vX.Y.Z
```

The tag must identify the published stable release. A rerun re-reads tap main, release currency and
the owned branch/PR: it reuses a matching open PR, accepts a matching merged no-op, and fails on
closed-unmerged, mismatched or ambiguous evidence. Failed/open PRs remain inspectable. Do not rerun
release-please/build/publish, rebuild/replace assets, force-push, delete/recreate tags or rewrite
tap history. Merge timeouts/ambiguous results stop without automatic retry or rollback. Inspect
current PR state before another run. Existing mutable releases are not converted or republished
by changing the repository setting and cannot pass the current published-release admission gate.

GitHub requires workflow-modification authorization when the release target's workflow tree
differs from the default branch. `GITHUB_TOKEN` cannot receive it. Keep `main` free of workflow
changes between draft/tag creation and publication.

### Trust boundary

Only `SHA256SUMS` and `TYPESCRIPT_SHA256SUMS` are signed. There is no signed tag or source commit.
The owner-confirmed primary fingerprint and cryptographically verified subkey binding are the
trust anchor. The repository key and self-signature do not substitute for an independent primary
channel. A recipient must establish the full primary fingerprint, confirm the subkey binding,
verify the detached signature over the checksum file, check an archive against it, and inspect the
bundle. Details are in [RELEASE_VERIFICATION.md](RELEASE_VERIFICATION.md).

No local test proves real event delivery, environment access, GPG import, upload, races or
publication. The action's `sha` is response metadata, not a resolved commit. It must equal this
push's `github.sha`, and the tag must peel to the same SHA. A non-SHA target, an older release pull
request after a newer push, or a tag resolving elsewhere stops after creation.

### Schema URL updates

A release pull request updates the release-pinned schema URL in
`internal/application/init/init.go`, `test/integration/cli/init_test.go`, the Go and TypeScript
example manifests (including issue-board), `docs/dev/ARCHITECTURE.md`, and the English and Spanish
policy references. The `init` marker stays in a Go comment outside the raw string, so generated
YAML keeps the exact first-line modeline and no marker. Example YAML uses an inline comment marker
and Markdown uses block markers outside fenced code.

The checked-in reference targets the release tag, so its URL can return 404 until the release run
reaches tag creation. Merge a release pull request only after the trust anchor is satisfied and the
owner is ready. A failed or delayed tag extends the gap until completion or revert.

## Local validation

Run the repository gates from a clean checkout. Authoritative commands, ordering and pins are in
[`validate.yml`](../../.github/workflows/validate.yml),
[LOCAL_QUALITY_SETUP.md](LOCAL_QUALITY_SETUP.md) and
[CODE_STYLE_AND_GUIDES.md](CODE_STYLE_AND_GUIDES.md). Snapshot, bundle and recipient commands are
in [RELEASE_VERIFICATION.md](RELEASE_VERIFICATION.md). The CLI black-box tests are the source of
truth for the intentional example assertions.

The Markdown physical-line checker enforces a 350-line maximum for the guidance scope through
rumdl's pinned experimental export/report protocol, separate from normal `rumdl check` and `fmt`
and their ignore/LSP semantics, while rumdl still owns width, formatting, MD057 links and MD051
anchors. Static quality prepares Python `3.12`. Python quality includes the checker modules.

## Workflow validation

actionlint `1.7.12` proves static syntax and expression consistency for all four workflows, not
event delivery, approvals, check conclusions or release-please API behavior. Local validation uses
a host `1.7.12`. The pinned Linux binary must not run on macOS. CI verifies its archive SHA-256 and
version. No setup action or wrapper is added. The pin predates `ubuntu-26.04`, so
[`.github/actionlint.yaml`](../../.github/actionlint.yaml) declares it. Remove that when the pin
knows the label.

Versions are pinned in the workflows, `LOCAL_QUALITY_SETUP.md` and release configuration. Action
updates require a reviewed commit-SHA change, not a floating tag. Do not expand job permissions.
Request only the needed scope.

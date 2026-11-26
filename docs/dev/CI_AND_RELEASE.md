# CI and release process

Valado uses two workflows:

- `.github/workflows/validate.yml` validates pull requests and pushes to
  `main`.
- `.github/workflows/release-please.yml` opens or updates a version pull
  request on `main`; it does not create tags or releases.

Validation is advisory: this repository does not configure branch protection,
required checks, CODEOWNERS, or provider-side enforcement.

## Validation workflow

The validation workflow runs one `Repository contracts` job with
`contents: read` permissions. It checks:

- the exact Go toolchain version, `go1.27.4`;
- a zero-output formatting check over tracked Go files;
- a build of the public CLI into the runner temporary directory;
- vet and the embedded-schema byte drift test;
- GolangCI-Lint `v2.15.0` configuration verification and the full lint;
- rumdl `0.3.5` version verification, Markdown checking, and formatting check;
- the full test suite and race tests;
- an offline Go-example smoke: the intentional `check` violation exits `1`,
  the relaxed policy exits `0`, and `policy diff` reports `equivalent: false`.

The workflow runs static checks before tests. It installs GolangCI-Lint with
the official action in `binary` install mode and does not add the linter to the
Go module graph, vendor tree, image, or release artifacts.

### Release pull request exclusion

The validation job is skipped only when every identity condition below matches.
The condition is job-level because `pull_request.branches-ignore` filters the
base branch, not the release pull request's head branch, and `paths-ignore`
would be unsafe because release pull requests update production `init.go`.

| Event | Head repository | Head branch | Pull request author | Triggering actor | Validation |
| --- | --- | --- | --- | --- | --- |
| `pull_request` | same repository | `release-please--branches--main` | `github-actions[bot]` | `github-actions[bot]` | job skipped |
| `pull_request` | same repository | `release-please--branches--main` | `github-actions[bot]` | human | runs |
| `pull_request` | same repository | any other branch | any | any | runs |
| `pull_request` | fork or other repository | any | any | any | runs |
| `push` to `main` | not applicable | not applicable | not applicable | any | runs |

A human push to the release branch changes `github.actor`, so validation runs
on the updated head. A fork or user-authored pull request runs even when its
branch name matches. A skipped job can still appear as a skipped check, and
GitHub may still create an approval-required workflow record. For pull-request
`opened`, `synchronize`, and `reopened` events, GitHub may require approval
before running workflows for `GITHUB_TOKEN`-created or updated pull requests.
Tag and release events created with `GITHUB_TOKEN` do not normally trigger
workflows. Do not assume validation ran for a release pull request.

GitHub reruns retain the initial triggering actor. This identity condition is
not a security boundary. It narrows automation noise for the repository's own
release pull requests; owners must review release pull request diffs, including
the generated schema URL and changelog.

Main branch validation remains important. The version bump changes the schema
URL emitted by `valado init`, which is observable CLI output, even when the
corresponding tag is not yet published.

## Release Please

Version pull requests use release-please in manifest mode for a single Go root
package:

- `release-please-config.json` sets `release-type: go`,
  `include-component-in-tag: false`, and `skip-github-release: true`;
- `.release-please-manifest.json` starts empty (`{}`);
- the root package sets `initial-version: 0.1.0`, so the first proposed version
  is `0.1.0` without claiming an earlier release;
- Conventional Commits drive SemVer and changelog changes with release-please's
  default strategy;
- later authorized tags use the form `vX.Y.Z` with no component prefix.

With the default strategy, `fix` proposes a patch, `feat` a minor, and a
breaking change a major; before 1.0.0 a breaking change therefore proposes
1.0.0 unless the owner later adopts a pre-1.0 policy. No `release-as` override
is configured. The configuration is validated against release-please 17.6.0's
exported config and manifest schemas.

The release workflow runs on pushes to `main` with job-scoped
`contents: write`, `issues: write`, and `pull-requests: write` permissions. The
workflow-level permission remains `contents: read`. It uses the repository
`GITHUB_TOKEN`, not a personal access token, and passes
`skip-github-release: true`. The owner must confirm that repository Actions
settings allow GitHub Actions to create pull requests; job permissions cannot
override a repository restriction.

Do not add a tag, GitHub release, signing, upload, deployment, or publishing
step here. The release workflow creates or updates the version pull request
only. Tagging and release assets remain a separate owner-authorized phase.
Adding or reviewing this configuration does not authorize dispatching the
workflow, opening a live release pull request, or creating a tag.

### Schema URL updates

A release pull request updates the release-pinned schema URL in exactly these
locations through the supported generic `extra-files` updater:

- `internal/application/init/init.go`;
- `cmd/di/run_test.go`;
- `examples/go/valado.yaml`;
- `examples/go/valado-relaxed.yaml`;
- `docs/dev/ARCHITECTURE.md`;
- `docs/policy-reference.md`.

The `init` starter keeps its schema URL in a Go constant with the marker in a Go
comment outside the raw literal. Generated YAML therefore keeps the exact
first-line modeline and contains no release-please marker. The example YAML
modelines carry an inline YAML comment marker after the URL, so the YAML
language server still resolves the URL. The Markdown references use block
markers outside the fenced code, so the marker text does not render in the
documentation.

The checked-in schema reference targets `v0.1.0`. No `v0.1.0` tag is created
by this configuration; the tag and schema path are published only by the
separately authorized release phase.

### Tag gap

The URL changes when the release pull request is merged, while the matching tag
and schema path do not exist until the separately authorized release phase
creates the tag. The schema URL can therefore return 404 during that window.

The owner accepts this gap only while the release process is actively underway.
Merge a release pull request only after the signing trust-anchor gate is
satisfied and the owner is ready to complete the separately authorized release.
A failed or delayed tag extends the gap until the release is completed or the
change is reverted.

### Pending release pull requests

release-please does not open a new release pull request while a merged release
pull request still has the pending release label and no matching tag. A merged
but untagged release pull request can therefore block subsequent version pull
requests. Do not add an automated label or tagging workaround. After the
trust-anchor gate and separate authorization, complete the release phase so the
pending pull request becomes tagged. If the release cannot be completed, stop
and resolve the pending state before merging further release pull requests.

### Manual release verification

The release packaging and verification boundary is in
[RELEASE_VERIFICATION.md](RELEASE_VERIFICATION.md). It is owner-executed, does
not change the release-please boundary above, and is blocked by the signing
trust anchor. The local packaging implementation is
[`.goreleaser.yaml`](../../.goreleaser.yaml). It builds the four targets in
snapshot mode, generates per-target dependency notices with go-licenses v2.0.1,
and produces `SHA256SUMS`. It contains no signing or publishing configuration;
signing, recipient signature verification, and publication are unimplemented and
require separate owner authorization.

## Local validation

Run the repository quality gates from a clean checkout. The authoritative
command list, ordering, and tool pins are in
[`.github/workflows/validate.yml`](../../.github/workflows/validate.yml) and
[Go style and guides](CODE_STYLE_AND_GUIDES.md); this document does not
duplicate them. The gates cover the exact Go version, formatting, build, vet,
schema drift, GolangCI-Lint, rumdl, tests, and race tests.

The intentional example outcomes are part of the same validation: the
unrelaxed `check` example exits `1`, the relaxed policy exits `0`, and
`policy diff` reports `equivalent: false`. The runnable repository and expected
outcomes are in [`examples/go/README.md`](../../examples/go/README.md); the CLI
black-box tests are the source of truth for the assertions.

## Workflow validation

Workflow files are checked with actionlint `1.7.12` using a locally installed
binary. actionlint proves static syntax and expression consistency; it does not
prove GitHub-hosted event delivery, approval prompts, check conclusions, or
release-please API behavior. Those behaviors cannot be verified without an
authorized remote workflow run.

## Action pins

| Action | Version | Commit SHA |
| --- | --- | --- |
| `actions/checkout` | `v7.0.1` | `3d3c42e5aac5ba805825da76410c181273ba90b1` |
| `actions/setup-go` | `v7.1.0` | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |
| `golangci/golangci-lint-action` | `v9.3.0` | `ba0d7d2ec06a0ea1cb5fa41b2e4a3ab91d21278a` |
| `rvben/rumdl` | `v0.3.5` | `ba563d6780c6119bd526c869a730b492c1ad54e5` |
| `googleapis/release-please-action` | `v5.0.0` | `45996ed1f6d02564a971a2fa1b5860e934307cf7` |

The release-please action bundles release-please `17.6.0`. Action updates
require a reviewed commit-SHA change, not a floating tag.

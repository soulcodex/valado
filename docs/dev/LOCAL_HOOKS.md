# Managed local hook contract

Managed hooks call the [baseline-aware guard](POLICY_GUARD.md) on the exact caller index. They
support local submission feedback, not policy approval, mandatory remote invocation or tamper-proof
enforcement against the same user. Read this contract before changing hook setup/replay, receipts,
launcher ownership, removal or language selection.

## Explicit setup and ownership

`valado hooks setup [root] --base <full-commit>` validates a committed ancestor of `HEAD` with a
valid applicable selected policy before preparing managed state. `--config` selects that policy,
and repeatable `--control` binds additional concrete caller controls. Setup discloses the baseline,
policy, context and shared-directory scope, then requires interactive confirmation or explicit
`--yes`. Noninteractive invocation without consent does not write.

`--adapter go|typescript` defaults to Go. Repeatable `--project` is TypeScript-only. Omitted
TypeScript projects mean root `tsconfig.json` and supported references, while an explicit list
replaces that default with one normalized union. TypeScript setup obtains stable context from the
same validated committed-baseline analysis before snapshot cleanup, never from uncommitted source
or another collector process. Missing/incompatible preparation cannot enroll a hook. Installed
family, profile and executable paths cannot be supplied by the original subject repository, even
when analysis uses a temporary committed snapshot or a tool path resolves through a symlink.

The Git adapter installs only into the repository's shared default hooks directory, applying to all
linked worktrees. It refuses a `core.hooksPath` override, configured native hooks, an existing
foreign pre-commit hook and ambiguous or changed managed state. It never rewrites another hook, Git
config, source, index or refs. The managed pair is `pre-commit` and `valado-pre-commit.json`.
Publication is exclusive, receipt first and launcher last. The launcher binds the running core
executable and the SHA-256 of exact receipt bytes, including their newline.

## Receipt compatibility

Existing Go receipts remain `valado-local-hooks/v1`, with unchanged encoding, accepted
interpretation, launcher marker and digest rules. TypeScript first enrollment explicitly creates
`valado-local-hooks/v2`. Its closed tagged context binds `typescript/v1`, canonical selected
projects, exact protocol/profile/build/lock/host and admitted executable identity. Changing
per-snapshot source/configuration/resolution digests are not receipt fields.

V2 rejects unknown/duplicate fields, unknown schema and malformed or incomplete compatibility. There
is no silent migration, receipt overwrite or compatibility relaxation. Repeating identical setup is
idempotent. A different existing receipt is a refusal requiring deliberate owner removal and
re-enrollment. Normal installed-compatible TypeScript family and profile preparation is required.
An ordinary development-identity core uses that same admission and receipt binding. There is no
build-variant hook exemption and no development environment executable override.

TypeScript receipts written under the previous `oxc-static-v2` profile do not decode under the
stable `oxc-static` profile and are reported as changed. Remove an old TypeScript receipt with its
matching pre-upgrade CLI before upgrading, then deliberately re-enroll with the new CLI. Because the
changed receipt is preserved, the new CLI's `hooks remove` refuses it rather than repairing or
deleting the managed pair.

## Replay and removal

`hooks check` is receipt-bound. It validates the managed pair, exact digest and current executable
before constructing one selected guard from the validated receipt. It accepts no adapter/project
or replacement-baseline override. The guard retains the receipt's expected compatibility, so an
unacknowledged tool/profile change cannot become a fresh ordinary pass. It checks the complete
staged index, not unstaged working-tree bytes or only the most recent commit.

Ordinary submission requires complete conforming implementation. A complete reviewable policy-only
proposal may be submitted for discussion without claiming readiness or approval. Mixed changes,
incomplete analysis and malformed evidence remain blocked. Cumulative policy/source separation,
reached-control review and consumer-owned approval/freshness/bypass responsibilities remain those
of the guard.

`valado hooks remove [root]` requires the same consent boundary and removes only the exact unchanged
Valado-owned pair. Missing state is idempotent, while foreign, partial or changed files are not
silently removed. Cleanup and runtime checks do not repair an installation or advance a baseline.

## Evidence boundaries

Default Go hook tests require no Rust. Opt-in TypeScript tests receive explicit prepared core and
collector paths and create owned temporary family/profile metadata. They prove receipt and guard
wiring, not signed acquisition, a user installation lifecycle or remote enforcement. The
[collector build and integration contract](COLLECTORS.md) and
[Action consumer contract](GITHUB_ACTION.md) keep those distinct preparation and consumer
boundaries.

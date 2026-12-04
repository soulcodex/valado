# Website operations

## Candidate and ownership

Marketing and documentation are separate static Astro applications in one pnpm workspace.
Marketing uses small native enhancements. Documentation uses Starlight with Pagefind search.
The approved Sites build is the visual reference, not the final production host.

| Application | Local built preview | Production origin |
| --- | --- | --- |
| Marketing | `http://127.0.0.1:4322/` | `https://valado.soulcodex.link/` |
| Documentation | `http://127.0.0.1:4332/` | `https://docs.valado.soulcodex.link/` |

English is unprefixed. Other registered languages use their code. Both production origins have
been deployed behind Cloudflare Access. Verify DNS, certificate and destination ownership when
changing their configuration. A local preview is not a remote deployment, and `noindex` does not
make a remotely deployed website private.

## Deployment contract

`shared/site.ts` is the source of truth for environment-specific website origins. Components,
documentation destinations, canonical URLs, locale alternatives and sitemaps consume that selection.
Same-site navigation uses relative paths. External repository and installer URLs stay external.

| Command | Link target | Marketing port | Documentation port |
| --- | --- | --- | --- |
| `pnpm dev` and `pnpm dev:docs` | Local development | `4321` | `4331` |
| `pnpm build` | Local built preview | `4322` | `4332` |
| `pnpm build:production` | Production origins | — | — |

`WEBSITE_DEPLOYMENT_TARGET` selects `development`, `local` or `production`. Invalid
values stop the build. Only production is indexable. Preview serves the URLs embedded by the build,
so run `pnpm build` before local preview instead of reusing a production artifact. The
existing `cloudflare:check` explicitly builds for production before packaging. Neither command
publishes.

Use Workers Static Assets and project-local pinned stable Wrangler. The earlier `cf` evaluation
identified a release candidate and did not establish production readiness. Reassess that choice
through current official release/support evidence before changing the toolchain.

- [Workers Static Assets](https://developers.cloudflare.com/workers/static-assets/)
- [Wrangler project installation](https://developers.cloudflare.com/workers/wrangler/install-and-update/)
- [cf release-candidate announcement](https://developers.cloudflare.com/changelog/post/2026-11-17-release-candidate/)

Each application owns a `wrangler.jsonc`. The website workspace pins Wrangler once as a development
dependency. Documentation is assets-only. Marketing serves static HTML and assets, with a small
video handler and one `ASSETS` binding. Keep provider configuration out of application content and
shared domain types. Neither application uses SSR or a database.

The default configurations have local Worker names and no routes. `workers_dev` and `preview_urls`
are disabled. The explicit `production` environment owns each production name and Custom Domain:

| Application | Production Worker | Custom Domain |
| --- | --- | --- |
| Marketing | `valado-public` | `valado.soulcodex.link` |
| Documentation | `valado-documentation` | `docs.valado.soulcodex.link` |

No account ID or credential is stored in source. Select the owning account when connecting Workers
Builds. Cloudflare owns the
Git integration and deployment credentials. Local remote commands select the account with
`CLOUDFLARE_ACCOUNT_ID`. Never put token values in commands, committed files or chat.

Cloudflare serves directory-index pages with a trailing slash, matching Astro's canonical URLs.
Unknown paths use the built `404.html` with an HTTP 404 status. There is no SPA fallback. Native
asset caching serves the images, fonts and search index. Workers Logs and Traces are enabled for
Worker invocations. Direct asset requests bypass a request handler, so those settings do not
establish static request analytics or field performance measurement.

### Video delivery

`/videos/*` runs through marketing's `cloudflare/video.ts`. It fetches the original MP4 from
`ASSETS`. Full responses stream through. Single byte-range requests buffer the bundled clip as a
Blob and return its requested slice with `206`, `Accept-Ranges` and `Content-Range`. The four
approved clips are under 3.5 MB each. Reassess buffering and hosting before introducing larger
media. Existing pages and media URLs stay the same. No separate storage resource is required.

Unsatisfiable ranges return `416`. Malformed or multiple ranges receive the full response. A
matching strong ETag in `If-Range` permits slicing. Other validators receive the full response.
`HEAD` keeps normal asset semantics. The browser revalidates video responses. Worker response
caching is disabled so every range reaches the adapter. Static Assets retains its native cache. The
deployed native Workers Caching configuration returned full `200` responses during earlier remote
verification, so it is not the implementation's range-serving mechanism.

Video traffic uses Worker request pricing. Local development and production declare the `ASSETS`
binding explicitly. `cloudflare:types` generates binding/runtime types, then an isolated TypeScript
check validates the handler. Verify first and repeated ranges, interior/suffix requests, validators,
full-file bytes, seeking and native Safari playback in the local Worker runtime before launch.
Repeat against production after the approved publication.

## Workers Builds setup

The normal release flow is `main` -> Cloudflare build and validation -> production. Connect
`soulcodex/valado` to both production Workers. A merge to `main` is the release decision after
initial activation. There is no staging environment, staging-promotion workflow or custom GitHub
Actions deployment pipeline. Library release automation and version alignment keep their existing
owners.

### Shared dashboard settings

| Setting | Value |
| --- | --- |
| Git provider | GitHub |
| Repository | `soulcodex/valado` |
| Production branch | `main` |
| Root directory | `website` for both Workers |
| Non-production branch builds | Disabled initially |
| Build watch paths | Default: every repository change |
| Build variable | `SKIP_DEPENDENCY_INSTALL=1` |
| Node version | Read `website/.node-version` |
| pnpm version | Read `packageManager` in `website/package.json` |
| Wrangler version | Use the pinned workspace dependency through `pnpm exec` |

Keep the root at `website`, not at either application directory. It owns the pnpm workspace,
lockfile, package-manager version and Node version file. Cloudflare checks out the repository,
so documentation can still import the normative schema and example outside the build root.
Do not narrow watch paths to `website/**` and omit those inputs. Default watch paths keep the
initial setup simple and build both sites on every merge.

### Per-Worker settings

| Setting | Marketing | Documentation |
| --- | --- | --- |
| Worker name | `valado-public` | `valado-documentation` |
| Build command | `pnpm install --frozen-lockfile && pnpm cloudflare:build:marketing` | `pnpm install --frozen-lockfile && pnpm cloudflare:build:docs` |
| Deploy command | `pnpm exec wrangler deploy --config public/wrangler.jsonc --env production` | `pnpm exec wrangler deploy --config documentation/wrangler.jsonc --env production` |
| Custom Domain | `valado.soulcodex.link` | `docs.valado.soulcodex.link` |

The build commands install from the frozen lockfile, select production origins, run the owning
application's ESLint/shared-type/Astro checks and build, then validate its generated HTML.
ESLint includes the 300-line authored source limit. A failing command stops the
build before deployment. `SKIP_DEPENDENCY_INSTALL=1` prevents a separate automatic dependency
install before that explicit command. Install scripts remain limited by `pnpm-workspace.yaml`.

The `production` Wrangler environment must appear in each deploy command. The default Wrangler
configuration has a local Worker name and no routes. Do not use the dashboard's default deploy
command or let a local build supply production HTML.

Workers Builds settings live in Cloudflare, not in Wrangler's `build` field. The commands they
invoke live in the repository. When a command changes, reconcile its dashboard setting with this
table. Cloudflare supplies the build's commit SHA as `WORKERS_CI_COMMIT_SHA` and displays the Git
revision in its build history. Use that full SHA when checking which revision was published.

The two Workers deploy independently. If one build fails, inspect and retry that Worker's build
for the intended commit. There is no atomic cross-Worker promotion system.

### Protected launch

Both production origins are protected by the `Valado websites` Cloudflare Access application.
It covers both exact hostnames and every path, including videos, Pagefind files and the schema.
The `Valado website owner` reusable Allow policy uses an exact email allowlist maintained in
Cloudflare. Authentication uses one-time email codes, with a 24-hour application session. There
is no Bypass or Service Auth policy. Do not broaden the allowlist or enable an alternative origin
without an explicit owner decision. Keep `workers_dev`, `preview_urls` and preview branch builds
disabled on both Workers.

Workers Builds connects `soulcodex/valado` to `main` for both applications with the settings above.
Both use the owner-approved `Valado websites Workers Builds` managed deployment token. The GitHub
app installation is limited to this repository. The provider's default build token grants broader
account permissions than these static sites require. Its scope was reviewed and approved by the
owner. Keep the token in Cloudflare and never copy its value into source or review evidence.

Access is separate from deployment. A successful build must not remove protection. Anonymous
requests must redirect to the Access login, including requests for media and search files. Test
owner sign-in and cross-site navigation as well. DNS and certificates must validate normally.
Local negative DNS caches can outlive creation of a new hostname, so compare the local resolver
with authoritative/public DNS before changing working Cloudflare records.

This is a private launch on the final origins. Search engines cannot crawl the protected content.
Removing Access requires a separate owner decision and completion of the public installer,
package and skill checks below. The privacy notice describes Access authentication and cookies
while protection is enabled. Recheck it when changing that configuration.

### Preparation boundary

Before first activation, merge the reviewed website sources and these settings into `main`,
complete the first-launch checks and obtain production publication approval. Connecting a new
Git repository or starting a build can trigger deployment. Do not connect, enable automatic
builds, create production Workers or change Custom Domains during preparation-only work.

At the first approved launch, create/connect the production Workers with the settings above.
Verify the selected repository, branch, root, build command and explicit production deploy command
before starting the build. Confirm the resulting commit and deployment IDs, HTTPS and both sites.
After activation, future merges to `main` deploy automatically without a separate approval stage.

## Local Cloudflare validation

Run from `website/` with the pinned Node and pnpm versions:

```sh
pnpm install --frozen-lockfile
pnpm cloudflare:check
```

`cloudflare:check` builds and typechecks both applications, validates their emitted HTML, then runs
Wrangler packaging with `--env production --dry-run` for each application. It does not upload or
activate a version. Packaging output stays in each application's ignored `.wrangler/production/`.
Check asset count and largest-file size against the account plan before release.

After building, start these in separate terminals to exercise Cloudflare's local asset runtime:

```sh
pnpm --filter @valado/public cloudflare:dev
pnpm --filter @valado/documentation cloudflare:dev
```

Marketing uses `http://127.0.0.1:4342/`. Documentation uses `http://127.0.0.1:4343/`. Both commands
pass `--local`, disable remote bindings and listen on loopback. They do not create remote previews
or publish either website. Inspector ports are separate so both can run together. The Astro preview
commands remain available for ordinary UI work. Worker-local serving retains the origins of its
input build. Use the Astro previews for cross-site local navigation on ports 4322/4332.

The workspace permits install scripts only for the reviewed pinned esbuild and workerd versions.
Review their scripts and update those version approvals when updating the corresponding tools.

## Review before production

Distinguish a protected website deployment from opening public access. Before and after deployment,
verify owner navigation, anonymous denial on both origins and representative media/search/schema
routes, and disabled alternate origins. Keep prior deployment IDs. Stop deployment if protection
cannot be verified. Website builds do not prove product runtime or acquisition behavior. Keep
those checks and their source-bound results in external execution evidence. Opening Access is a
separate owner decision and requires verified public onboarding.

Review changes through local Astro previews and the local Wrangler runtime above. No staging
Workers, staging build targets or remote branch previews are maintained. Adding another remote
environment requires an explicit decision.

Local previews use the same installation experience as the deployed website.
Anonymous installer and Homebrew smoke checks remain public-onboarding gates. A local build or
preview does not prove remote serving, public installer availability, DNS or certificate coverage.

## Production bootstrap and recovery

The first production publication and enabling the Git integration require an explicit user
decision. Preparing these files does not publish or activate either Worker. Before first
publication, verify the selected account, integration permissions, active zone, existing DNS
records and ownership of both hostnames. Confirm certificate coverage for the exact names,
including the nested documentation hostname.

The following manual commands are for an approved initial bootstrap or recovery. Routine releases
use Workers Builds. Run local checks and confirm the intended full commit SHA first. From
`website/`:

```sh
pnpm exec wrangler deploy --config public/wrangler.jsonc --env production
pnpm exec wrangler deploy --config documentation/wrangler.jsonc --env production
```

These commands upload and activate each build and reconcile its Custom Domain. Do not run them
during preparation. Rebuild with `pnpm cloudflare:check` immediately before manual production
packaging to select production origins and remove local-preview indexing restrictions. Do not reuse
the production environment for a shared preview.

Record each deployed version ID and retain the corresponding static build and committed
configuration. Check the platform's rollback limitations before restoring a version. DNS and domain
changes need separate verification and recovery. Do not install a second competing CLI toolchain.

For a routine recovery, revert the bad change on `main` and let Workers Builds publish the fix.
For urgent recovery, select a known-good version under the affected Worker's Deployments page and
choose Rollback. Revert the source change as well so the next merge does not restore the problem.
Recover both Workers when a shared change affects both sites. Rollback does not restore external
resources or DNS. Check version retention and asset compatibility for pages already loaded.

## First-launch checks and ongoing releases

Follow the [mandatory design gate](DESIGN.md#mandatory-change-gate). Build/typecheck both apps and
validate HTML, locale coverage, links, metadata, schema bytes, artwork and actual interactions.
Inspect desktop/mobile previews in every registered locale with the user before publishing.

Before cutover, verify anonymous source access, both installer commands and every external CTA. Keep
the approved cURL + Bash and Homebrew experience. Missing public installer artifacts block public
onboarding rather than triggering another onboarding redesign. Website work does not authorize
publishing the CLI, implementing its installer or creating a Homebrew tap.

Use local previews to check statuses, unknown-route 404s, robots/sitemaps, canonical hosts, media,
search and locale counterparts before first launch. Prevent local-preview indexing controls from
reaching production. Verify remote HTTP behavior and certificates after the approved launch.

Retain a known-good deployment and verify the recovery path before cutover. For ongoing work,
review and validate affected changes before merging. Cloudflare independently runs each site's
build and HTML validation on every push to `main`. No separate manual promotion or release tag is
needed. Shared changes need review of both sites even though their builds run independently.

## Verification limits and follow-up

Static validation and local browser checks do not prove remote behavior or field performance.
Complete native text zoom/reduced-motion checks and repeatable performance lab baselines before
release. Field LCP, INP and CLS require real-user data after launch. Do not claim them from a build.

After authorized deployment, check remote HTTP behavior and locale links again. Search Console
indexing/sitemap follow-up and field metrics depend on available account access and data. Keep the
Sites reference until the user decides its post-cutover role. Do not remove it as a side effect.

## Provider references

- [Workers Builds Git integration](https://developers.cloudflare.com/workers/ci-cd/builds/git-integration/)
- [Build and deploy settings](https://developers.cloudflare.com/workers/ci-cd/builds/configuration/)
- [Monorepos and Wrangler environments](https://developers.cloudflare.com/workers/ci-cd/builds/advanced-setups/)
- [Build image and pinned tool versions](https://developers.cloudflare.com/workers/ci-cd/builds/build-image/)
- [Static site routing and 404 handling](https://developers.cloudflare.com/workers/static-assets/routing/static-site-generation/)
- [HTML URL handling](https://developers.cloudflare.com/workers/static-assets/routing/advanced/html-handling/)
- [Custom Domains and certificates](https://developers.cloudflare.com/workers/configuration/routing/custom-domains/)
- [Workers platform limits](https://developers.cloudflare.com/workers/platform/limits/)
- [Static Assets range limitation and Worker delivery](https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/#range-requests)
- [Worker response caching configuration](https://developers.cloudflare.com/workers/cache/configuration/)
- [Static Assets headers](https://developers.cloudflare.com/workers/static-assets/headers/)
- [Workers rollback](https://developers.cloudflare.com/workers/versions-and-deployments/rollbacks/)

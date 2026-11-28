# Website operations

## Candidate and ownership

Marketing and documentation are separate static Astro applications in one pnpm workspace.
Marketing uses small native enhancements. Documentation uses Starlight with Pagefind search.
The approved Sites build is the visual reference, not the final production host.

| Application | Local built preview | Proposed production origin |
| --- | --- | --- |
| Marketing | `http://127.0.0.1:4322/` | `https://valado.soulcodex.link/` |
| Documentation | `http://127.0.0.1:4332/` | `https://docs.valado.soulcodex.link/` |

English is unprefixed. Other registered languages use their code. Both production names still
require account, DNS, certificate and destination verification before publication. A local preview
is not a remote deployment, and `noindex` does not make a remotely deployed preview private.

## Deployment contract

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

These are prepared destinations, not verified remote resources. No account ID or credential is
stored in source. The account is selected with `CLOUDFLARE_ACCOUNT_ID` when a remote operation is
authorized. Use an account-scoped `CLOUDFLARE_API_TOKEN` through the protected deployment
environment. Never put token values in commands, committed files or chat.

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

Unsatisfiable ranges return `416`. Malformed or multiple ranges receive the full response.
A matching strong ETag in `If-Range` permits slicing. Other validators receive the full response.
`HEAD` keeps normal asset semantics. The browser revalidates video responses. Worker response
caching is disabled so every range reaches the adapter. Static Assets retains its native cache.
The deployed native Workers Caching configuration returned full `200` responses during staging
verification, so it is not the implementation's range-serving mechanism.

Video traffic uses Worker request pricing. Staging and production declare the `ASSETS` binding
explicitly. `cloudflare:types` generates binding/runtime types, then an isolated TypeScript check
validates the handler. Verify first and repeated ranges, interior/suffix requests, validators,
full-file bytes, seeking and native Safari playback on a remote preview before release.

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

Marketing uses `http://127.0.0.1:4342/`. Documentation uses `http://127.0.0.1:4343/`.
Both commands pass `--local`, disable remote bindings and listen on loopback. They do not create
remote previews or publish either website. Inspector ports are separate so both can run together.
The Astro preview commands remain available for ordinary UI work.

The workspace permits install scripts only for the reviewed pinned esbuild and workerd versions.
Review their scripts and update those version approvals when updating the corresponding tools.

## Remote staging

The approved staging audience is public and unlisted. Both sites exclude indexing with a
`noindex, nofollow` response header, page metadata and disallowing robots. This is not sign-in
protection. The staging environments have no custom-domain routes and cannot reconcile production
DNS through their deployment configuration.

| Application | Staging Worker | Staging origin |
| --- | --- | --- |
| Marketing | `valado-public-staging` | `https://valado-public-staging.robertojosegn55.workers.dev/` |
| Documentation | `valado-documentation-staging` | `https://valado-documentation-staging.robertojosegn55.workers.dev/` |

After confirming the account and authorization, run from `website/`:

```sh
pnpm cloudflare:check:staging
pnpm exec wrangler deploy --config public/wrangler.jsonc --env staging
pnpm exec wrangler deploy --config documentation/wrangler.jsonc --env staging
```

The first command builds with `WEBSITE_DEPLOYMENT_TARGET=staging`, validates HTML and dry-runs both
staging configurations. The next commands upload and activate those builds. Staging origins,
canonicals, locale alternatives and cross-site links are selected together by `shared/site.ts`.
`shared/hosting.ts` emits `_headers` after each build. Check both target and emitted artifacts
before uploading. Do not deploy a production build to staging or a staging build to production.

Verify remote HTTPS, noindex headers, robots, sitemaps, unknown-route status, cross-site links,
installation tabs, Pagefind search and video delivery. Record deployed version IDs and evidence.
Installer endpoints and Homebrew publication are separate release checks. Their intended commands
remain in staging so the approved onboarding can be reviewed before the CLI release.

## Production publication

Remote deployment is a separate user decision. No automatic deployment workflow is enabled. Before
the first publication, verify the selected account, token permissions, active zone, existing DNS
records and ownership of both prepared hostnames. Confirm Custom Domain certificate coverage for
the exact names, including the nested documentation hostname.

Run the local checks, confirm the intended commit, then inspect the target with the authenticated
deployment identity. After the release gate and publication approval, the commands from `website/`
are:

```sh
pnpm exec wrangler deploy --config public/wrangler.jsonc --env production
pnpm exec wrangler deploy --config documentation/wrangler.jsonc --env production
```

These commands upload and activate each build and reconcile its Custom Domain. They are not preview
commands. Do not run them during preparation. Rebuild with `pnpm cloudflare:check` immediately
before production packaging to restore production origins and remove staging indexing restrictions.
Do not reuse the production environment for a shared preview.

Record each deployed version ID and retain the corresponding static build and committed
configuration. Check the platform's rollback limitations before restoring a version. DNS and domain
changes need separate verification and recovery. Do not install a second competing CLI toolchain.

## Release gate

Follow the [mandatory design gate](DESIGN.md#mandatory-change-gate). Build/typecheck both apps and
validate HTML, locale coverage, links, metadata, schema bytes, artwork and actual interactions.
Inspect desktop/mobile EN/ES previews with the user before publishing.

Before cutover, verify anonymous source access, both installer commands and every external CTA.
Keep the approved cURL + Bash and Homebrew experience. Missing public installer artifacts block
production rather than triggering another onboarding redesign. Website work does not authorize
publishing the CLI, implementing its installer or creating a Homebrew tap.

Stage each build separately. Check real statuses, unknown-route 404s, robots/sitemaps, canonical
hosts, media, search, locale counterparts and certificates. Prevent staging indexing controls from
reaching production. Agree on the preview audience before making a remote preview accessible.

Retain a known-good build and exercise recovery before cutover. Marketing-only changes validate
its consumer. Documentation-only changes validate documentation. Shared changes validate both.
Guidance-only changes do not deploy either application.

## Verification limits and follow-up

Static validation and local browser checks do not prove remote behavior or field performance.
Complete native text zoom/reduced-motion checks and repeatable performance lab baselines before
release. Field LCP, INP and CLS require real-user data after launch. Do not claim them from a build.

After authorized deployment, check remote HTTP behavior and locale links again. Search Console
indexing/sitemap follow-up and field metrics depend on available account access and data. Keep the
Sites reference until the user decides its post-cutover role. Do not remove it as a side effect.

## Provider references

- [Static site routing and 404 handling](https://developers.cloudflare.com/workers/static-assets/routing/static-site-generation/)
- [HTML URL handling](https://developers.cloudflare.com/workers/static-assets/routing/advanced/html-handling/)
- [Custom Domains and certificates](https://developers.cloudflare.com/workers/configuration/routing/custom-domains/)
- [Workers platform limits](https://developers.cloudflare.com/workers/platform/limits/)
- [Static Assets range limitation and Worker delivery](https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/#range-requests)
- [Worker response caching configuration](https://developers.cloudflare.com/workers/cache/configuration/)
- [Static Assets headers](https://developers.cloudflare.com/workers/static-assets/headers/)
- [Workers rollback](https://developers.cloudflare.com/workers/versions-and-deployments/rollbacks/)

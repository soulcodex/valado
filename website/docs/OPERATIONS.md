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

Cloudflare configuration, credentials, deployment jobs, staging and production cutover are not
created by the local website implementation. Before deployment, pin stable Wrangler, give each
application an owned configuration, verify asset limits, and exercise a packaging dry run. Use
pnpm for website tooling commands. Do not install a second competing deployment toolchain.

## Release gate

Follow the [mandatory design gate](DESIGN.md#mandatory-change-gate). Build/typecheck both apps and
validate HTML, locale coverage, links, metadata, schema bytes, artwork and actual interactions.
Inspect desktop/mobile EN/ES previews with the user before publishing.

Before cutover, verify anonymous source/installation access and every external CTA. The source
repository was private and had no published release when the marketing candidate was prepared.
Recheck availability. Never restore placeholder installers to fill the page.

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

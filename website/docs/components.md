# Website component contracts

Read the affected section before changing the hero, story, footer, installation UI or documentation
shell. The [mandatory design gate](DESIGN.md#mandatory-change-gate) applies to every public change.

## Hero, story, and footer

- Retain the desktop wordmark/headline beside the hedgehog within its organic green orbit.
- Keep tilted floating stickers at upper left, upper right, and lower left. Keep "You declare"
  close to the quills, with visual proximity comparable to the other stickers.
- Leave the mascot's eyes and mouth unobstructed at every width and in every registered locale. Keep
  the approved eye/mouth animation as well as breathing/micro-reactions when motion is allowed.
- Preserve the header wordmark's original ratio and width: 152 CSS px on desktop and 132 CSS px
  on mobile. Preserve the header's baseline proportions.
- Keep the GitHub button's official Octocat and the approved button/sticker treatment.
- Preserve the problem-first, continuous story, capability CTAs, section order, and four
  45-second videos. Maintain their intentional playback and readable surrounding explanation.
- Keep the CI enforcement notice readable: Valado reports. Required-check and bypass settings
  determine whether the workflow blocks merging. Do not turn it back into fine print.
- Preserve the mobile footer's clear centered brand, navigation, and copyright groups.
  Copyright remains soulcodex with the current year. Render a useful year in static HTML and
  maintain the calendar-year behavior without introducing a backend.

English copy is preserved verbatim except for authorized installation updates and verified
product-alignment corrections under the root repository guidance.
Move it into content catalogs without rewriting headlines, terminology, CTAs, or paragraph
structure. Necessary language-selection labels and corrected production destinations are
functional additions. Update affected localized wording together when product behavior changes.
Further editorial changes require a separate decision.

## Installation integrity

Preserve the approved installation section: a clear introduction, GitHub link, tabbed dark terminal,
copy action, and onward link before the first-policy CTA. Stack the columns on mobile. Keep the
terminal, tabs and feedback usable at narrow widths without horizontal page overflow. Switching
methods must preserve terminal height and the positions of its controls and following content.
Size from the tallest method at the current width rather than a fixed pixel height per language.
Copy feedback reuses the footer caption area. Do not reserve an empty row below the controls.

Both applications show cURL + Bash and Homebrew from one shared method contract. Present installed
CLI onboarding, not source-building instructions. Keep release preparation out of the installation
copy. Before public onboarding, execute smoke checks against the actual public artifacts. Report
their results in execution evidence rather than adding temporal notices to the website.

Go is the first language tab and the default. Use compact icon-only language tabs with accessible
language names. Python is disabled and grayscale, without a badge, status copy, commands or
selectable panel. Keyboard navigation skips disabled options. Separate language selection from
cURL + Bash and Homebrew with a thin brown divider. Do not insert adapter descriptions between
the two tab groups. Method selection persists across language changes.
Installation and quick-start language selection stay consistent within each page. Keyboard arrows,
Home and End stay within their own tab group. Reserve panel height across all variants at the
current width. Without JavaScript, expose each recipe with a readable language/method label.

Translate explanations, controls and feedback. Keep executable syntax literal and copied commands
on one valid shell line even when they wrap visually. Public task guides assume the `valado`
command is installed on `PATH`. Windows instructions require a supported Windows installation path.
Adding installers, publishing packages and releasing the CLI remain separate product work.

## Documentation appearance

Use the same brand assets, fonts, tokens, surfaces, borders, and reusable UI primitives in the
documentation shell. Keep the reading layout clear, with usable search, sidebar, heading links,
and mobile navigation. Starlight's starter appearance must not replace the approved identity.
Scope documentation overrides to the [documentation application](../documentation/) and preserve
the framework's accessibility behavior when replacing components.

# Website responsiveness and accessibility

Read before changing layout, interaction, keyboard behavior, animation or media. Apply the
[mandatory design gate](DESIGN.md#mandatory-change-gate) in every affected locale.

## Mobile-first layout and accessibility

Design the base CSS for narrow viewports and enhance it for larger containers. Maintain readable
gutters, type size, line height, and content measure. Preserve the approved desktop composition
through responsive layout rules rather than applying desktop coordinates to a smaller canvas.

Translated wording may be adapted to fit the layout when it preserves the same meaning, technical
conditions, and actor roles. Prefer concise, natural wording in the target language over literal
English sentence structure. Review each adaptation for semantic equivalence and rendered fit. Longer
text must still wrap naturally within the shared English composition. Revise wording instead of
changing layout or type size for a locale. Do not rewrite approved English, omit qualifications, or
shrink translations into unreadable type. Do not force headings or chips onto a single line on small
screens. Keep body paragraphs start-aligned and avoid full justification, awkward isolated words,
and excessively long lines.

Use semantic landmarks/headings, visible focus, a working skip link, accessible controls, and
keyboard-operable navigation, tabs, language links, and media. Controls should provide at least
44 by 44 CSS px interaction areas where feasible without overlapping neighboring targets.
Do not communicate a finding or selection through color alone.
Keep every language-menu option visible within the viewport, including menus anchored in the
mobile navigation footer.

Verify 320, 375, 390, 768, 1024, and 1440 CSS px widths plus intermediate sizes where layouts
change. Include mobile landscape, increased text size/200% zoom, long translated labels, and
keyboard focus. Check clipping, horizontal overflow, sticky-header anchors, button wrapping,
mascot occlusion, video controls, and footer distribution. Allow local code blocks to scroll
without making the page scroll horizontally.

Use screenshots at the same viewport/scale for baseline comparison. Review every affected locale
through the entire page, not just the hero. Check mascot/sticker positions and facial frames
closely when a change affects their stage.

## Motion and media

Preserve the approved motion character and story continuity. Keep reading content available
immediately and avoid animation that hides essential text until JavaScript runs. Respect
`prefers-reduced-motion`, keep a complete still mascot, and remove nonessential scroll/motion
effects in that mode. Pause nonessential offscreen animation and clean up its lifecycle.

Provide deliberate video play/pause/replay and native controls as a usable baseline. Coordinate
playback so multiple stories do not compete. Keep poster frames and avoid preloading every MP4 on
initial load. Preserve the approved video files and do not change their runtime or baked-in English
text during localization. Identify the footage as English and provide reviewed summaries/transcripts
in each translated locale. Localize any surrounding controls and captions that are actually
supplied.

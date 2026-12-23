## Switching between desktop and mobile drops focus from the sidebar
- where: internal/site/assets/layout.html:49 (placeSidebar)
- scenario: Tab to a sidebar link on the guide and resize across 940px. Both branches remove and reinsert the sidebar using before/after, which blurs its focused descendant. The next Tab no longer continues from the link the reader was using. The focused link should survive the change in layout.
- evidence: read
- severity: medium
- fix: internal/site/assets/layout.html
- size: function
- cause: reparenting a focused subtree without preserving focus
- confidence: sure

## Previews hide every state after the first when scripting is blocked
- where: internal/site/assets/layout.html:46 (inline preview script)
- scenario: Open the Jobs recipe in a browser with JavaScript disabled or inline scripts blocked. The busy, quiet, and unreachable buttons are visible, but only busy can be read. The other frames are hidden by CSS and the only control that reveals them is the blocked click handler. Readers should still be able to inspect all documented states.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html, internal/site/assets/site.css
- size: design
- cause: preview states are hidden before their controls are available
- confidence: sure

## Submenu chevrons can overlap labels and slip below subtitles
- where: internal/site/assets/site.css:360 (.chev)
- scenario: In the Jobs recipe pattern, a job and command string that fills its preview row can run under the chevron because the absolute right inset is 10px and the row reserves only 12px on that side. Adding a documented subtitle makes the chevron's auto vertical position follow the subtitle block, where it can sit at the bottom edge or on the next row. The row needs a reserved chevron column and an explicit alignment to the label.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: line
- cause: out-of-flow chevron with no reserved space or vertical anchor
- confidence: sure

## Small documentation links and selected state buttons have low contrast in the light theme
- where: internal/site/assets/site.css:63 (a)
- scenario: Read an article link or select the quiet state on the Jobs recipe in light mode. The same #c0653a and #faf7f2 pair is used in both directions, giving about 3.81:1 contrast for normal-sized text. The current sidebar link has about 3.46:1 on #f2ece3. These labels need at least 4.5:1.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: line
- cause: light-theme accent reused as normal-sized text color
- confidence: sure

## Dark-theme submenu focus makes the label harder to read
- where: internal/site/assets/site.css:358 (.row.sub:focus)
- scenario: Tab to a job row or hover its Logs action in the dark theme. The highlighted label becomes white on #e79a6c, about 2.27:1 contrast at the preview's 13px font size. The highlighted row should retain readable text when hovered or focused.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: line
- cause: fixed white highlight text on a light dark-theme accent
- confidence: sure

## Leading plain badges run into the menu label
- where: internal/site/assets/site.css:289 (.run)
- scenario: Preview a row with text `Web` and a plain badge `{text: "443", at: start, plain: true}`. The figure emits the badge immediately before the label without whitespace, and the CSS puts the badge's only margin on the left, yielding `443Web` with a gap at the row's leading edge. The gap should separate the badge from the label.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css, internal/site/figure/figure.go
- size: line
- cause: trailing-badge spacing applied to both badge positions
- confidence: sure

## A preview pill can wrap its text onto a second line
- where: internal/site/assets/site.css:283 (.pill)
- scenario: Preview a row with a badge such as `Awaiting approval from the production release team` in the 260px preview column. The inline-block pill shrinks to the available width and wraps between words because it inherits normal whitespace handling. The schema specifies that a pill is one line.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: normal whitespace wrapping inside a badge pill
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css
<!-- done: 7 findings, files read: 2 -->

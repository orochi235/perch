## Dark-mode preview highlights make menu labels and status badges hard to read
- where: internal/site/assets/site.css:264 (.statusitem), internal/site/assets/site.css:357 (.row.action:hover and .row.sub:focus)
- scenario: Open the Jobs recipe in dark mode with the busy state selected, then Tab to a job row → both the status count and the focused job label use white on the light orange accent (#e79a6c), about 2.3:1 contrast, so small text is harder to read even when highlighted. They should use foreground ink that stays legible on the accent.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: hard-coded white foreground paired with a theme-dependent accent
- confidence: sure

## Selected state tabs have low text contrast in the light theme
- where: internal/site/assets/site.css:245 (.state[aria-pressed="true"])
- scenario: Open the Jobs recipe in light mode → the selected busy tab paints its 12px label in #faf7f2 on #c0653a, about 3.8:1 contrast, making the active state's label harder to read. The selected control should retain readable text contrast.
- evidence: read
- severity: low
- fix:
- size: line
- cause: page background reused as active control ink
- confidence: sure

## Submenu indicators share space with their labels and can fall below subtitles
- where: internal/site/assets/site.css:360 (.chev)
- scenario: A Jobs-style each row produces a command label that fills its first line, or a submenu row supplies a subtitle as allowed by the schema → the absolutely positioned chevron can overlap the label at its right edge, and with a subtitle its automatic vertical position comes after the block subtitle. The indicator should have a reserved column and align with the label.
- evidence: read
- severity: low
- fix:
- size: function
- cause: out-of-flow chevron with no reserved width or explicit vertical alignment
- confidence: sure

## Crossing the responsive breakpoint drops focus from a sidebar link
- where: internal/site/assets/layout.html:49 (placeSidebar)
- scenario: Tab to a sidebar link, then resize the window across 940px → before()/after() remove and reinsert the focused link's ancestor, which clears keyboard focus. Tabbing should resume from the same sidebar link after the layout changes.
- evidence: read
- severity: low
- fix:
- size: function
- cause: focus lost during DOM reordering
- confidence: sure

## The top navigation and page pager have indistinguishable landmark names
- where: internal/site/assets/layout.html:12 (top navigation), internal/site/assets/layout.html:36 (pager)
- scenario: Open the landmarks list in a screen reader on a recipe page → the top-level site links and the previous/next links both appear as unnamed navigation landmarks. Each should identify its different destination set so users can select it from the landmark list.
- evidence: read
- severity: low
- fix:
- size: line
- cause: separate navigation landmarks have no accessible labels
- confidence: sure

## Status text wraps inside a fixed-height status item
- where: internal/site/assets/site.css:274 (.statusitem), internal/site/assets/site.css:323 (.badge)
- scenario: Adapt the schema's inbox example so the command returns a multiword badge such as “12 items waiting for a reply” and view it in the 260px preview column → the status flex item can shrink and its text can wrap, while the item is still only 18px tall. The badge should stay on one line and handle excess width without drawing into the menu.
- evidence: read
- severity: low
- fix:
- size: function
- cause: wrapping flex content inside fixed-height chrome
- confidence: likely

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 6 findings, files read: 2 -->

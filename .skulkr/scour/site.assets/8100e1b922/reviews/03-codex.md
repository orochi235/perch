## The header navigation overflows narrow phone viewports
- where: internal/site/assets/site.css:92 (.top-nav)
- scenario: Open the docs at 320 CSS pixels. The four links and three 20px gaps exceed the 288px content width left by the mobile header padding. The outer header can wrap the navigation onto another line, but the navigation itself still overflows, pushing the rightmost link outside the intended viewport.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: wrapping applied only to the outer flex container
- confidence: sure

## Desktop preview submenus open beyond the right viewport edge
- where: internal/site/assets/site.css:339 (.submenu)
- scenario: At 1024 CSS pixels, hover a running job in the Jobs recipe's busy preview. The 260px preview ends 28px from the viewport edge and the submenu starts 92% across its row, leaving about 49px for a submenu at least 150px wide. The reader has to scroll sideways to see the entries that the recipe is demonstrating.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: unconditional rightward submenu positioning
- confidence: sure

## Changing preview states leaves the active state invisible to screen readers
- where: internal/site/assets/layout.html:51 (preview click handler)
- scenario: Tab to Quiet in the Jobs recipe and activate it with Space. The prior button and the selected button differ only by CSS class, while focus on a button is also possible without selecting it. A screen reader cannot identify which state is active when navigating those buttons.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: visual-only selection state
- confidence: sure

## Wide schema tables push the document beyond phone viewports
- where: internal/site/assets/site.css:197 (table)
- scenario: Open the watch reference at 320 CSS pixels. The three-column qualifier table has unbreakable headers and long inline code such as `launchagent`, plus 24px padding per column. Its minimum content width can exceed the 288px main column, so reading the last column requires scrolling the whole page sideways.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: table minimum width has no local overflow container
- confidence: likely

## YAML comments are hard to read in both themes
- where: internal/site/assets/site.css:190 (.yaml .c)
- scenario: Read the inline comment explaining that `~` is required in the writing-a-template example. Normal-size comments use #a3968a on #fffdfa in light mode and #7d7067 on #1a1512 in dark mode. Both combinations fall below 4.5:1, with light-mode contrast about 2.8:1, reducing the legibility of instructions embedded in the example.
- evidence: read
- severity: low
- fix:
- size: line
- cause: low-contrast comment palette
- confidence: sure

## Artwork previews omit the status tint dot
- where: internal/site/assets/site.css:299 (.tint-dot .icon::after)
- scenario: Add the documented dot tint to a status icon such as the Custom icons recipe's `ci-pass` asset. The preview emits the asset as an img, which cannot render the generated pseudo-element. The Swift runtime composites the dot onto the artwork, and the schema explicitly supports dot tint on artwork.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: generated content attached to a replaced element
- confidence: sure

## The Tint example shows accent tint as whole-glyph tint
- where: internal/site/assets/site.css:295 (.tint-glyph .icon, .tint-accent .icon)
- scenario: Compare Staging and Dev in the deploy example under Tint. Staging applies its orange accent to every stroke of the look-alike, just as Dev applies its green glyph tint to every stroke. The native accent configuration keeps the primary part in the normal label color and affects only secondary parts.
- evidence: read
- severity: medium
- fix: internal/site/figure/symbols.go
- size: design
- cause: both tint styles assign one color to all SVG strokes
- confidence: sure

## Opaque chip previews keep foreground colors that can disappear on the tint
- where: internal/site/assets/site.css:297 (.tint-chip .chip)
- scenario: Change the documented inbox chip to `color: "#000000"` and `opacity: 1` and view its waiting state in light mode. Both the wrapped badge and symbol keep the near-black status text color on black, while the native chip uses white ink on that patch.
- evidence: read
- severity: medium
- fix: internal/site/figure/tint.go
- size: function
- cause: chip background changes without its foreground
- confidence: sure

## A disabled submenu in the preview still opens and highlights
- where: internal/site/assets/site.css:348 (.row.sub:hover > .submenu)
- scenario: Set `enabled: false` on a job's submenu in the Jobs example. The figure marks the row as both sub and label, then the hover and focus selectors reveal its children and the row receives the same highlight as an enabled submenu. The native item is disabled.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: submenu interaction selectors ignore the disabled row class
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 9 findings, files read: 2 -->

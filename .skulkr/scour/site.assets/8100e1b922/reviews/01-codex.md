## Desktop job submenus extend past the right edge of the viewport
- where: internal/site/assets/site.css:339 (`.submenu`)
- scenario: Open the busy state of the Jobs recipe at a 1024px viewport and hover a job. The 260px menu ends about 28px from the viewport edge, and the submenu starts 92% across it and is at least 150px wide. Its right side falls outside the viewport, where the Logs and Kill preview should fit beside the parent.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: fixed rightward placement without room for the flyout
- confidence: sure

## Disabled submenu previews still open and highlight
- where: internal/site/assets/site.css:348 (`.row.sub:hover > .submenu`)
- scenario: A documented submenu item with `enabled: false` and visible children renders as `row sub label`. On desktop, hovering or focusing it reveals its children and highlights it like a live submenu. The app disables the parent instead.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: function
- cause: submenu interaction ignores the disabled row class
- confidence: sure

## Submenu styles override disabled rows and headers
- where: internal/site/assets/site.css:349 (`.submenu .row`)
- scenario: A child without an action or a child with `enabled: false` has class `row label`, but displays in the same foreground as actionable children. A nested section header also loses its muted color, and a focused nested submenu keeps the ordinary foreground against the accent highlight.
- evidence: read
- severity: low
- fix:
- size: line
- cause: later universal descendant color overrides row states
- confidence: sure

## Sticky header covers headings reached through documentation links
- where: internal/site/assets/site.css:71 (`.top`)
- scenario: Follow the Icons sidebar's Icon assets link, or a schema link to a heading such as Badges. Fragment navigation positions the heading at the top of the scrollport, where the fixed-height sticky header covers it. The linked heading should be visible on arrival.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: sticky header height omitted from fragment scroll offset
- confidence: sure

## Status tint dots disappear on artwork
- where: internal/site/assets/site.css:299 (`.tint-dot .icon::after`)
- scenario: Add the documented `tint: teal` to a preview with an artwork status icon like the Custom icons recipe. The renderer emits an img and CSS tries to put the dot on its ::after pseudo-element, which does not render on replaced images. Swift composites the dot onto the artwork.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: function
- cause: generated content attached to an img element
- confidence: sure

## Accent tint colors the entire preview symbol
- where: internal/site/assets/site.css:295 (`.tint-glyph .icon, .tint-accent .icon`)
- scenario: Choose staging in the Tint reference's deploy example. The Lucide symbol takes orange on every currentColor stroke, the same result as glyph tint. The documented Swift palette colors the secondary part and preserves the primary foreground, and a single-part symbol stays plain.
- evidence: read
- severity: low
- fix: internal/site/figure/symbols.go
- size: design
- cause: accent and glyph share a whole-icon color
- confidence: sure

## Opaque chip and menu previews omit the contrasting foreground
- where: internal/site/assets/site.css:296 (`.tint-chip .icon`), internal/site/assets/site.css:325 (`.menu-tinted .menu`)
- scenario: Preview a light-mode chip with `color: "#000000", opacity: 1, wrap: all, menu: true` and a badge. The symbol, badge and menu rows retain near-black foregrounds over a black patch. The app switches to white above the documented 60% opacity threshold for this color.
- evidence: read
- severity: low
- fix: internal/site/figure/tint.go, internal/site/figure/figure.go
- size: function
- cause: tint styles apply the patch color without its corresponding foreground
- confidence: sure

## State buttons leave their selection invisible to assistive technology
- where: internal/site/assets/layout.html:51 (preview click handler)
- scenario: Tab to the Jobs recipe's quiet state and activate it with Space using a screen reader. The selected class and visible frame change, but the buttons have no selected or pressed state before or after the interaction. The active state should be exposed on initial render and when switching.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: selection represented only by a CSS class
- confidence: sure

## A shortcut can spill out of a row with a subtitle
- where: internal/site/assets/site.css:331 (`.row > .key`)
- scenario: Add `subtitle: "Refresh now"` to the schema's Reload action with `key: cmd+r`. The renderer appends the shortcut after the block-level subtitle, so the right float starts after the subtitle and adds no height to the row. It can draw over the next row instead of staying beside the action inside its own row.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: function
- cause: shortcut floated after a block without containment
- confidence: sure

## YAML comments are too faint to read at the default code size
- where: internal/site/assets/site.css:190 (`.yaml .c`)
- scenario: Read the required-parameter comment in the Writing a template example in light mode. The 13.5px italic comment uses #a3968a on #fffdfa, about 2.8:1 contrast, so the explanation is hard to read. Dark mode also uses a low-contrast comment color.
- evidence: read
- severity: low
- fix:
- size: line
- cause: foreground and code background have insufficient contrast
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 10 findings, files read: 2 -->

## Sticky header covers linked reference headings
- where: internal/site/assets/site.css:72 (.top)
- scenario: Follow the Hotkey link in the app reference table or the LaunchAgents link in the sidebar. Fragment navigation aligns the heading to the top of the viewport beneath the sticky header. The heading and the beginning of its section are covered until the reader scrolls back. Fragment targets need clearance for the header, including when it wraps on mobile.
- evidence: read
- severity: medium
- fix: none
- size: line
- cause: no scroll offset for fragment targets
- confidence: sure

## Job preview submenus extend beyond the right edge of ordinary desktop windows
- where: internal/site/assets/site.css:339 (.submenu)
- scenario: Open the Jobs recipe at a 1024 px viewport and hover a job in the busy state. The preview is near the right edge and the submenu starts at 92% of the row width, then extends another 150 px or more. The viewport shows only part of the submenu and the visitor must scroll horizontally to see the rest. The preview should open the submenu on the side with room.
- evidence: read
- severity: medium
- fix: none
- size: function
- cause: unconditional rightward submenu placement
- confidence: sure

## Active preview state is exposed only through styling
- where: internal/site/assets/layout.html:51 (preview click handler)
- scenario: Use a screen reader to select quiet in the Jobs recipe. The plain buttons expose neither the initial active state nor the new active state. The click handler updates classes only, so the reader cannot identify the selected preview from its controls. Initial rendering and subsequent activation should expose the same selected state programmatically.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: selection represented only by CSS classes
- confidence: sure

## Accent tint preview recolors the entire glyph
- where: internal/site/assets/site.css:295 (.tint-accent .icon)
- scenario: View the staging state of the deploy example in the Tint reference. The preview sets currentColor to orange on the entire Lucide shippingbox SVG, which is drawn with a single stroke color. The runtime's accent style preserves the primary part of the symbol and tints only its secondary part, so the preview shows the same scope of recoloring as glyph tint.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go, internal/site/figure/symbols/shippingbox.svg
- size: design
- cause: accent and glyph share a whole-icon color rule
- confidence: sure

## Strong preview tints do not switch to the app's contrasting text color
- where: internal/site/assets/site.css:325 (.menu-tinted .menu)
- scenario: Adapt the reference's inbox example to use a dark chip tint with opacity 1 and menu true. On the light site, its preview draws dark menu text on the dark tint, and the wrapped chip keeps the same dark ink. The generated app switches both to white for this tint once opacity reaches 60%.
- evidence: read
- severity: low
- fix: internal/site/figure/tint.go, internal/site/figure/figure.go
- size: function
- cause: preview applies tint background without the runtime's foreground selection
- confidence: sure

## Disabled submenu children lose their disabled color
- where: internal/site/assets/site.css:349 (.submenu .row)
- scenario: Put a live action and an action with enabled: false inside a submenu, as allowed by the menu schema. The renderer gives the disabled child the label class, but the later submenu rule has the same specificity as .row.label and overrides its muted color. A disabled action reads like its live sibling until the reader tries to preview the hover state. The same disabled action at the top level stays visibly muted.
- evidence: read
- severity: low
- fix: none
- size: line
- cause: submenu foreground overrides semantic row foreground
- confidence: sure

## Preview shortcuts can spill out of the row they describe
- where: internal/site/assets/site.css:331 (.row > .key)
- scenario: Give the documented Reload action both its cmd+r shortcut and a subtitle. The renderer emits the shortcut after the block-level subtitle. The right float starts below that subtitle, and the row does not contain the float, so the shortcut can extend into the next row or beyond the bottom of the menu. It should stay aligned with Reload inside its own row.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: function
- cause: floated shortcut follows a block subtitle without float containment
- confidence: sure

## Mobile keyboard focus jumps past the article to the sidebar
- where: internal/site/assets/site.css:376 (mobile .sidebar)
- scenario: On a narrow viewport, Tab from the header through the page. The sidebar is visually below the main content but still precedes it in source order. Focus scrolls past the article to the sidebar links, then jumps back up to the article. The keyboard sequence should follow the displayed reading order.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html
- size: function
- cause: CSS reorders focusable regions independently of DOM order
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 8 findings, files read: 2 -->

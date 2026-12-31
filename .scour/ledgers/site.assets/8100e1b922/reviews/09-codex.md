## Escape can close a different submenu from the one being used with the keyboard
- where: internal/site/assets/layout.html:80 (Escape key handler)
- scenario: In the Jobs recipe's busy preview on desktop, Tab to the first job row to open its submenu, then move the pointer onto the third job row without clicking. Escape closes the third job's hovered submenu first because it occurs later in the document. The focused job's submenu stays open. Escape should dismiss the submenu in the active keyboard path first.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html
- size: function
- cause: reverse DOM order used for both pointer and focus paths
- confidence: sure

## Narrow pages without JavaScript tab through the visually trailing sidebar first
- where: internal/site/assets/site.css:426 (narrow shell layout)
- scenario: On an 800px-wide browser with scripts disabled, open the Jobs recipe and press Tab after the header links. The sidebar is drawn after the article but its links receive focus first, which can scroll past the article and then back up when focus reaches its content. Reading and focus order should agree in the script-free layout.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html, internal/site/assets/site.css
- size: design
- cause: visual order depends on CSS while DOM order depends on JavaScript
- confidence: sure

## Repeated leftward submenu placement can put items outside the viewport
- where: internal/site/assets/site.css:389 (desktop submenu placement)
- scenario: At a desktop width of 960px, preview an ordinary nested Tools → Deploy → Production → Region menu with enough text to make its flyouts wide, or continue nesting until the 150px minimum widths exhaust the space to the left. Every flyout extends left regardless of how much room remains. Once a flyout's left edge goes beyond the viewport, its labels or entire rows can be unreachable. The layout should keep each flyout on screen.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html, internal/site/assets/site.css
- size: design
- cause: fixed left placement with no viewport fit check
- confidence: sure

## Outlined badge previews fade the foreground along with the border
- where: internal/site/assets/site.css:301 (.pill.outline)
- scenario: Show a menu badge with `text: Running` and `fg: "#74685c"` and omit `bg`. The generated AppKit menu draws the chosen foreground at full strength and fades only the outline. The web preview applies 70% opacity to the entire pill, making its text and any symbol lighter against the menu in light mode.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: element-wide opacity used for a translucent border
- confidence: sure

## A preview shortcut can fall below its row title
- where: internal/site/assets/site.css:371 (.row > .key)
- scenario: In a 260px desktop preview, turn the schema's Reload example into a longer action label such as “Reload repository status” while keeping `key: cmd+r`, then use a label size of 18. The markup emits the float after the title, so when the existing inline content leaves too little room for the shortcut, the browser can place it on a lower line. The shortcut should have space reserved on the title's first line.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go, internal/site/assets/site.css
- size: function
- cause: trailing float does not reserve room before title layout
- confidence: likely

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 5 findings, files read: 2 -->

## Sidebar links lose keyboard focus when the layout crosses 940px
- where: internal/site/assets/layout.html:49 (placeSidebar)
- scenario: Tab to a sidebar link, then resize the browser or rotate a tablet across 940px. The handler moves the focused link's ancestor with after() or before(), which detaches and reinserts it and loses focus. Continued keyboard navigation should retain the focused link and proceed from there in the new reading order.
- evidence: read
- severity: medium
- size: function
- cause: reparenting without preserving focus
- confidence: sure

## Light theme text falls below 4.5:1 contrast on ordinary controls and links
- where: internal/site/assets/site.css:13 (--accent)
- scenario: In light mode, read a Guide article link, the selected sidebar entry, or the pressed state button in the Jobs recipe. The shared orange produces approximately 3.81:1 against the article background and pressed-button text, and 3.46:1 against the selected sidebar background. White highlighted menu text also reaches only 4.07:1. These normal-size labels should reach 4.5:1.
- evidence: read
- severity: medium
- size: line
- cause: light-theme accent serves as both text and control fill with insufficient contrast
- confidence: sure

## Submenu chevrons have no reserved space in the label line
- where: internal/site/assets/site.css:360 (.chev)
- scenario: Preview a submenu with a normal-length job description that fills its last text line. The label can extend to 12px from the right while the absolutely positioned chevron sits 10px from the right, so the last letters can intersect the chevron. A submenu row should reserve a column for the indicator.
- evidence: read
- severity: low
- size: line
- cause: out-of-flow indicator shares label space
- confidence: sure

## A submenu subtitle can place the chevron below the row
- where: internal/site/assets/site.css:360 (.chev)
- scenario: Add a documented subtitle to a submenu row in the Jobs recipe. nodeHTML emits its chevron after the subtitle, which is a block. The chevron's automatic static vertical position is after that block, and its absolute positioning adds no height, so it can intrude into the following row instead of appearing alongside the submenu label.
- evidence: read
- severity: low
- size: line
- cause: missing vertical inset on an out-of-flow indicator
- confidence: likely

## Desktop preview submenus cover the example without an in-place dismissal
- where: internal/site/assets/site.css:375 (.row.sub:hover, .row.sub:focus, .row.sub:focus-within)
- scenario: On the Jobs recipe at desktop width, hover over a busy job or Tab to it. The submenu opens over the adjacent YAML, and pressing Escape leaves it there because its visibility depends only on hover or focus. The reader should be able to dismiss the overlay without moving the pointer or keyboard focus.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html
- size: function
- cause: hover and focus visibility have no dismissal state
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css
<!-- done: 5 findings, files read: 2 -->

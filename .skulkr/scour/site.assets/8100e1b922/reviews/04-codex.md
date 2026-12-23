## Resizing across the mobile breakpoint drops focus from the sidebar
- where: internal/site/assets/layout.html:49 (placeSidebar)
- scenario: Tab to a sidebar link and resize across 940px, for example by rotating a tablet → moving the containing aside with before()/after() removes and reinserts the focused element, so the next Tab no longer continues from that link. The focused link should survive the layout change.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: DOM reparenting without focus preservation
- confidence: sure

## The active preview state is hard to read in light mode
- where: internal/site/assets/site.css:245 (.state[aria-pressed="true"])
- scenario: Open the Jobs recipe in light mode → the selected 12px state label uses #faf7f2 on #c0653a, giving 3.81:1 contrast where normal-sized text needs 4.5:1. Selecting a state makes its label harder to read.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: accent reused as a small-text background
- confidence: sure

## Dark-mode preview highlights wash out white text
- where: internal/site/assets/site.css:358 (.row.action:hover, .row.sub:hover, .row.sub:focus)
- scenario: In dark mode, Tab to the first job in the Jobs recipe or hover its Logs action → the highlighted label is white on #e79a6c, giving 2.27:1 contrast. The same palette hides the status count on the busy state's untinted item at line 271. The highlighted row and status count should remain readable.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: light foreground fixed across color schemes
- confidence: sure

## Light-mode documentation links fall below normal-text contrast
- where: internal/site/assets/site.css:62 (a)
- scenario: In light mode, read an inline reference link in the schema or the current page link in the sidebar → the accent gives 3.81:1 against the page and 3.46:1 against the current link's background at line 137. Both are below 4.5:1 for normal text.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: low-contrast link accent on light surfaces
- confidence: sure

## A leading plain badge runs into the menu label
- where: internal/site/assets/site.css:289 (.run)
- scenario: Preview a menu item labeled Deploy with a plain badge {text: Ready, at: start, plain: true} → withBadges writes the badge span immediately before the title, and .run only adds left margin. The result reads ReadyDeploy, with the spacing on the row's outer edge. The badge and label should have space between them.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: line
- cause: badge spacing assumes trailing placement
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 5 findings, files read: 2 -->

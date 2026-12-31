## The resize handler treats sidebar links hidden behind the sticky header as visible
- where: internal/site/assets/layout.html:94 (sidebar IntersectionObserver)
- scenario: Focus a sidebar link at desktop width, then scroll it fully behind the sticky header while keeping focus and resize across 940px. The link still intersects the viewport, so the handler scrolls to it after moving the sidebar below the article. A link already out of sight should keep focus without pulling the reader away from the article.
- evidence: read
- severity: low
- fix:
- size: function
- cause: visibility observation includes the area covered by the sticky header
- confidence: sure

## Interrupted page loads leave preview states behind inert buttons
- where: internal/site/assets/layout.html:7 (preview enhancement)
- scenario: Stop a slow Jobs recipe page load after the preview markup arrives and before the script at the end of the page runs. The header script has already enabled the CSS that hides Quiet and Unreachable and shows the state buttons. The buttons have no listeners, so only Busy is readable. Preview states should remain readable until switching has been initialized.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: function
- cause: enhanced styling enabled before event handlers are installed
- confidence: sure

## A hovered job submenu can cover the submenu opened by keyboard focus
- where: internal/site/assets/site.css:411 (submenu visibility)
- scenario: At desktop width on the Jobs recipe, Tab to the first job row and leave focus there while moving the pointer onto the second job row. Both submenus stay open in the same area to the left. The second is painted over the first because they have the same stacking level and it comes later in the document. The focused job's Logs and Kill rows should stay readable until focus moves or its submenu is dismissed.
- evidence: read
- severity: low
- fix:
- size: line
- cause: independent hover and focus popups share a stacking level
- confidence: sure

## Safari 13 cannot open desktop preview submenus
- where: internal/site/assets/site.css:411 (submenu visibility)
- scenario: Open the Jobs recipe in Safari 13 at desktop width, where the layout script explicitly supports this browser. Hover a job or Tab to it. Safari 13 discards the opening selector because it uses the unprefixed :is() pseudo-class, so the default display:none keeps Logs and Kill hidden for both inputs.
- evidence: read
- severity: low
- fix:
- size: line
- cause: submenu visibility depends on an unsupported selector
- confidence: sure

## A subtitle shifts the flyout below its trigger
- where: internal/site/assets/site.css:400 (submenu grid placement)
- scenario: Give a submenu item a subtitle as the schema permits, then hover the title at desktop width. The subtitle creates a second grid row, so line 3 exists and anchors the absolutely positioned flyout near the bottom of the trigger. Moving straight left from the title can leave the trigger above the flyout and close it before the pointer reaches it. The flyout should line up with its trigger as it does for items without subtitles.
- evidence: read
- severity: low
- fix:
- size: line
- cause: desktop absolute positioning inherits the grid placement for inline submenus
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 5 findings, files read: 2 -->

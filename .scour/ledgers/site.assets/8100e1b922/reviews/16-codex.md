## Sidebar visibility tracking counts links hidden behind the sticky header
- where: internal/site/assets/layout.html:94 (sidebar IntersectionObserver)
- scenario: Tab to a sidebar link on a wide page, then scroll down just enough to put that focused link behind the sticky header while its box is still inside the viewport. Narrow the window past 940px. The observer still reports the link as intersecting, so the sidebar move scrolls to the link below the article and loses the reader's place. The resize should leave an already hidden link offscreen.
- evidence: read
- severity: low
- fix:
- size: function
- cause: viewport intersection ignores the sticky header
- confidence: sure

## Preview state controls can hide all alternate states before they are usable
- where: internal/site/assets/layout.html:7 (preview script initialization)
- scenario: On the Jobs recipe, allow the head's inline script while blocking the individual state-button script with a script hash policy. The head adds `js`, which makes CSS hide the quiet and unreachable frames. The buttons remain visible but never switch frames, and the catch block cannot run for a blocked script. The preview should display all three named frames whenever its state controls cannot run.
- evidence: read
- severity: low
- fix:
- size: function
- cause: enhanced mode is enabled before its handlers are installed
- confidence: sure

## Two job submenus can overlap and show actions for the wrong job
- where: internal/site/assets/site.css:411 (submenu display selector)
- scenario: In the desktop Jobs recipe's busy preview, Tab to the first job row and leave focus there, then hover the second job row. Both flyouts open at the same horizontal position, one row apart. The second paints over the lower part of the first, so the first job's Kill row can be covered by the second job's Logs row. Only one sibling flyout should be visible at a time so the action tooltips stay associated with their job.
- evidence: read
- severity: low
- fix:
- size: function
- cause: hover and keyboard focus independently open competing sibling flyouts
- confidence: sure

## Desktop submenus stay hidden in Safari 13
- where: internal/site/assets/site.css:411 (submenu display selector)
- scenario: Open the Jobs recipe in Safari 13 on a Mac with a pointer and a viewport wider than 940px. The stylesheet's `:is()` selector is unsupported, so neither hovering a job nor tabbing to it can override the base `display: none`. The preview should reveal its Logs and Kill rows on hover and focus. The layout script explicitly provides a Safari 13 compatibility path for the sidebar.
- evidence: read
- severity: low
- fix:
- size: line
- cause: the sole desktop reveal rule uses unsupported selector syntax
- confidence: sure

## Menu group separators disappear in forced colors
- where: internal/site/assets/site.css:391 (.sep)
- scenario: View the busy Jobs preview in Windows High Contrast mode. The two separator divs are drawn solely with a background fill, which forced colors replaces with the same Canvas background as the menu. The counts, job rows and Quit then run together without their separators. A system-colored line should still divide the groups.
- evidence: read
- severity: low
- fix:
- size: line
- cause: separators rely on an overridden background color
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css
<!-- done: 5 findings, files read: 2 -->

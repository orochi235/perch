## Sidebar resize mistakes a link behind the sticky header for a visible link
- where: internal/site/assets/layout.html:94 (placeSidebar visibility tracking)
- scenario: Focus a sidebar link on desktop, then scroll it just behind the sticky header while keeping focus. Resize across 940px. The observer still counts the covered link as intersecting, so the resize scrolls to the newly relocated sidebar even though the focused link was out of sight. The visibility test should exclude the region covered by the header.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: viewport intersection ignores the sticky header
- confidence: sure

## Hovering a second job can cover the submenu of the keyboard-focused job
- where: internal/site/assets/site.css:411 (desktop submenu visibility)
- scenario: In the Jobs recipe's busy state on desktop, Tab to the first job and move the pointer over the second job while leaving focus on the first. Both submenus open to the same side. The two-item panels overlap because the job rows are only one line apart, and the later panel paints over part of the focused job's panel. The preview should show a single unobscured submenu at that menu level.
- evidence: read
- severity: medium
- fix: internal/site/assets/layout.html
- size: function
- cause: independent hover and focus opening for sibling rows
- confidence: sure

## Desktop submenus never open in Safari 13
- where: internal/site/assets/site.css:411 (desktop submenu visibility)
- scenario: Open the Jobs recipe's busy state in Safari 13 on a Mac with a wide window and hover or focus a job. The browser drops the opening selector because it uses unsupported :is(). The submenu keeps display: none even though the page script explicitly handles Safari 13 and the row can take focus. A supported selector should expose the Logs and Kill rows.
- evidence: read
- severity: low
- fix: —
- size: line
- cause: submenu visibility depends on an unsupported selector
- confidence: sure

## Forced-colors mode erases separators in menu previews
- where: internal/site/assets/site.css:391 (.sep)
- scenario: View the Jobs recipe's busy state in Windows High Contrast mode in Edge. The browser forces both the menu and its empty separator elements to the canvas background, so both divider lines disappear. The preview should keep the divisions above the job group and above Quit visible with a system color.
- evidence: read
- severity: low
- fix: —
- size: line
- cause: separator drawn only as a background color
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 4 findings, files read: 2 -->

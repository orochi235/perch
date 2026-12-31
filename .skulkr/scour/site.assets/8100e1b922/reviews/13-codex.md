## Escape can close another submenu while the keyboard-focused submenu stays open
- where: internal/site/assets/layout.html:80 (Escape keydown handler)
- scenario: On the desktop Jobs recipe in the busy state, Tab to the first job and leave the pointer over the third job. Both submenus open through the CSS hover and focus selectors. Press Escape while the first job still has focus → the third job's popup closes because it occurs later in document order, and the focused job's popup stays open. Escape should dismiss the popup in the active keyboard branch first.
- evidence: read
- severity: low
- size: function
- cause: reverse document order conflates pointer and keyboard branches
- confidence: sure

## Changing the layout can move the focused sidebar link off screen
- where: internal/site/assets/layout.html:55 (placeSidebar)
- scenario: Near the top of the Jobs recipe at desktop width, Tab to a visible sidebar link and narrow the window past 940px → the link moves below the long article and regains focus with scrolling suppressed, leaving the active keyboard target off screen. The focused link should stay visible when focus is restored.
- evidence: read
- severity: low
- size: line
- cause: focus restoration suppresses scrolling after relocating the navigation
- confidence: sure

## Narrow pages put the sidebar first in the tab order when scripts are blocked
- where: internal/site/assets/layout.html:23 (sidebar markup)
- scenario: Open the Jobs recipe at phone width with JavaScript disabled and Tab past the top links → focus jumps to the sidebar below the article and traverses all its links before reaching the article's preview or pager. The displayed reading order puts the article before the sidebar, and keyboard traversal should follow that order even in the script-free view.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: design
- cause: the default DOM order matches only the wide layout
- confidence: sure

## Preview menus lose AppKit's shared icon column
- where: internal/site/assets/site.css:384 (.row > .icon)
- scenario: Open the Jobs recipe in the busy state. Quit has a power icon while the job rows have no icon → their titles start in the same column as the power icon, and Quit's title starts farther right. AppKit reserves an icon column for the whole menu so the titles align. The schema explicitly keeps that column even with gutter: false.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: function
- cause: icons are inline additions to individual rows
- confidence: sure

## Opaque menu tints can make preview text hard to read in light mode
- where: internal/site/assets/site.css:354 (.menu-tinted .menu)
- scenario: In light mode, preview a chip with color "#767676", opacity 0.6, and menu: true, using the documented tint options. figure.tintInk picks white for the tint and the stylesheet paints white text over roughly #ababaa because the remaining 40% comes from the light menu base. That gives about 2.3:1 contrast for normal menu text. AppKit's MenuGlass switches the underlying menu to the dark appearance when the tint calls for white ink.
- evidence: read
- severity: low
- size: function
- cause: opaque tint changes text ink while the menu base keeps the reader's appearance
- confidence: sure

## Dark-mode links in article prose are identifiable only by color before hover
- where: internal/site/assets/site.css:64 (base anchor styles)
- scenario: Read the Jobs recipe in dark mode. Inline links use an unadorned color with less than 2:1 contrast against surrounding text. A reader who cannot distinguish the colors has no visible link cue until they happen to hover or focus it. Article links should have a visible cue in the resting state.
- evidence: read
- severity: low
- size: line
- cause: default underlines are removed from inline links
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 6 findings, files read: 2 -->

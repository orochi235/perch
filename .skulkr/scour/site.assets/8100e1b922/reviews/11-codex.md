## Escape can close a different submenu from the one in use
- where: internal/site/assets/layout.html:80 (document keydown handler)
- scenario: On the Jobs recipe's Busy preview at desktop width, leave the pointer over the second job and Tab to the first. Both submenus qualify as open. Escape walks backward through document order and closes the second job's submenu, leaving the submenu on the keyboard-focused job open. Escape should close the active keyboard branch, or the hovered branch when no submenu has focus.
- evidence: read
- severity: low
- fix:
- size: function
- cause: document order substitutes for active submenu selection
- confidence: sure

## Mobile keyboard navigation reaches the visually last sidebar before the article
- where: internal/site/assets/site.css:426 (narrow layout)
- scenario: Open the Jobs recipe at a narrow viewport with JavaScript disabled, a mode the previews explicitly support. After the header links, Tab goes through the sidebar links below the article before jumping back up to the article's links. The keyboard order should follow the displayed order. The script normally moves the sidebar after main, but the CSS reorders it even when that script cannot run.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html
- size: function
- cause: visual reordering depends on JavaScript for matching DOM order
- confidence: sure

## Preview badges collapse spaces that the app draws
- where: internal/site/assets/site.css:339 (badge and pill whitespace)
- scenario: Use the documented literal badge text in a menu item to show a padded port label such as `text: "port  443"`. The app keeps the two spaces when it draws the pill, and the preview renderer passes them through to HTML, but `white-space: nowrap` collapses them into one in the preview. The preview should retain the spacing on its single line.
- evidence: read
- severity: low
- fix:
- size: line
- cause: nowrap collapses repeated spaces
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 3 findings, files read: 2 -->

## A dismissed preview submenu cannot be reopened from its focused row with the keyboard
- where: internal/site/assets/layout.html:109 (submenu listeners)
- scenario: On the desktop Jobs recipe, Tab to a job row to open its submenu and press Escape. Focus stays on the job row and the submenu closes. Enter and Space on that row do nothing, since reopening requires a new mouse entry or a focus transition from outside the row. A reader should be able to reopen the submenu from the focused row.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: the focusable submenu trigger has no keyboard activation behavior
- confidence: sure

## Resizing can scroll to a focused sidebar link that was hidden behind the sticky header
- where: internal/site/assets/layout.html:96 (sidebar focus observer)
- scenario: Focus a sidebar link, then scroll it underneath the sticky header without moving focus. With the link fully covered but still inside the viewport, narrow the window past 940px. The observer still reports the link as visible and the layout script scrolls to its new position below the article instead of preserving the reader's scroll position.
- evidence: read
- severity: low
- size: function
- cause: viewport intersection ignores the sticky header's occlusion
- confidence: sure

## The desktop Jobs and Homebrew previews cannot show their submenus in Safari 13
- where: internal/site/assets/site.css:411 (desktop submenu reveal selector)
- scenario: Open either recipe in desktop Safari 13 at a width above 940px and hover or Tab to a submenu row. The stylesheet hides the submenu by default and Safari 13 discards the reveal rule containing `:is()`, leaving its contents inaccessible. The layout script explicitly accommodates this browser for the same desktop layout.
- evidence: read
- severity: low
- size: line
- cause: the only desktop submenu reveal rule uses an unsupported selector
- confidence: sure

## A large toggle label can overlap its checkmark in the preview
- where: internal/site/assets/site.css:396 (row checkmark)
- scenario: Add `size: 32` to the documented Start Worker at Login toggle and preview a state in which it is checked. The row scales the checkmark with the title but reserves a fixed 12px gutter. The enlarged checkmark extends into the title column, while the app applies this font size to the title and leaves the checkmark to AppKit.
- evidence: read
- severity: low
- size: line
- cause: the checkmark inherits the customized title font size
- confidence: likely

## A search field preview collapses spaces in its placeholder
- where: internal/site/assets/site.css:382 (preview search field)
- scenario: Change the documented search field to `field: "Find  a  job"` and render it as a preview. The app passes the string through to the native placeholder with both spaces in each gap. The browser collapses each gap to one space because the preview field inherits normal HTML whitespace handling.
- evidence: read
- severity: low
- size: line
- cause: the search placeholder has no whitespace-preserving style
- confidence: sure

## Files read
internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 5 findings, files read: 2 -->

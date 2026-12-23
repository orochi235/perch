## Resizing across the sidebar breakpoint drops keyboard focus
- where: internal/site/assets/layout.html:49 (placeSidebar)
- scenario: Tab to a sidebar link, then resize the browser across 940px → moving the sidebar with before() or after() removes and reinserts the focused link's ancestor, resetting focus. The reader should be able to activate the same link or continue tabbing from it after resizing.
- evidence: read
- severity: low
- fix: internal/site/assets/layout.html
- size: function
- cause: DOM reinsertion without preserving focus
- confidence: sure

## Submenu arrows can overlap their row labels
- where: internal/site/assets/site.css:348 (.row)
- scenario: Open the Jobs recipe's busy state and narrow the preview, or enlarge its text until a job label fills the row → the label can occupy the same right-hand strip as the absolutely positioned chevron. The row reserves 12px on the right while the chevron begins 10px from the right plus its own glyph width. The label should wrap before that strip.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css, internal/site/figure/figure.go
- size: function
- cause: submenu indicator is outside the text flow with no reserved width
- confidence: sure

## Light mode gives prose links and selected state labels insufficient contrast
- where: internal/site/assets/site.css:13 (:root)
- scenario: Read a guide link or select a preview state in light mode → the accent #c0653a against #faf7f2 yields about 3.8:1 contrast, below 4.5:1 for the site's normal-size text. This applies in both directions because the selected state label uses the page background as its text color.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: line
- cause: shared light accent is too light for normal text
- confidence: sure

## Files read

internal/site/assets/layout.html
internal/site/assets/site.css

<!-- done: 3 findings, files read: 2 -->

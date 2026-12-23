## A symbol in a disabled submenu can fail the site build
- where: internal/site/figure/symbols.go:57 (MissingSymbols)
- scenario: An `enabled: false` submenu contains a valid SF Symbol with no bundled Lucide substitute. The figure renders only the disabled parent, but the symbol walk visits its hidden children and makes the site build fail for a symbol it never draws.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure_test.go
- size: line
- cause: symbol traversal ignores submenu visibility
- confidence: sure

## Artwork in a tinted menu uses the page appearance instead of the menu appearance
- where: internal/site/figure/figure.go:104 (iconHTML)
- scenario: A light-mode reader views a preview with an opaque dark menu tint and a row icon that ships a dark PNG. Its picture chooses the light-menu asset by OS media query. The app sets the menu to dark Aqua and therefore selects the dark-menu image, as the schema specifies. A light menu tint on a dark page produces the reverse mismatch.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: function
- cause: artwork variant selection lacks menu appearance
- confidence: sure

## An absent dynamic artwork file turns an iconless row into a site build error
- where: internal/site/figure/figure.go:102 (iconHTML)
- scenario: A documented templated asset name resolves to `offline` in one sample state and no `offline.png` is shipped. AppKit leaves the row iconless, but Preview.swift still encodes the name. The figure emits an image URL for it, and the site's checkLinks rejects the missing PNG.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: function
- cause: figure assumes every resolved asset exists
- confidence: sure

## Search field previews omit the magnifier
- where: internal/site/figure/figure.go:189 (nodeHTML)
- scenario: The documented `field: Search GitHub` creates an AppKit search field with a magnifier. The figure draws only a bordered placeholder. With the documented empty placeholder it shows a blank rectangle with no search affordance.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: function
- cause: field markup renders only the placeholder
- confidence: sure

## Pill badge symbols touch their text
- where: internal/site/figure/figure.go:146 (withBadges)
- scenario: A pill with `symbol: network` and `text: ":5173"` places the glyph span immediately before a text node. The CSS gap uses `.glyph:not(:last-child)`, but text nodes do not participate in that selector, so the gap is missing. Swift's pill adds a gap whenever a glyph and text are both present.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: badge spacing relies on an element sibling the renderer does not emit
- confidence: sure

## Plain scalar continuations lose their context after trailing spaces
- where: internal/site/figure/highlight.go:149 (value)
- scenario: A valid multiline `text: a` followed by an indented `'b' c` is highlighted as one scalar when the first line ends immediately after `a`. Adding ordinary trailing spaces after `a` leaves the YAML value unchanged, but the scanner colors `'b'` as its own quoted string because plainEnd trims the spaces before the end-of-line comparison.
- evidence: read
- severity: low
- fix: internal/site/figure/figure_test.go
- size: line
- cause: continuation uses the trimmed token boundary
- confidence: sure

## A plain scalar starting with a number is colored as two different YAML types
- where: internal/site/figure/highlight.go:144 (value)
- scenario: A menu label written as `text: 123` with an indented continuation `widgets` is the single string `123 widgets`. The highlighter emits number markup for the first line before checking whether the scalar continues.
- evidence: read
- severity: low
- fix: internal/site/figure/figure_test.go
- size: function
- cause: scalar classification precedes folding
- confidence: sure

## Quoted mapping keys are colored as string values
- where: internal/site/figure/highlight.go:102 (value)
- scenario: Writing a valid mapping such as `{"text": "Reload"}` styles both the key and value as strings. The equivalent plain key receives key markup. The quote scanner commits to string markup before the following colon can classify the token.
- evidence: read
- severity: low
- fix: internal/site/figure/figure_test.go
- size: function
- cause: quoted tokens are emitted before key detection
- confidence: sure

## Decimal exponents are uncolored while version-like strings are colored as numbers
- where: internal/site/figure/highlight.go:205 (isNumber)
- scenario: A valid `size: 1.2e1` is a numeric value, while a plain label `text: 1.2.3` is a string. The number check rejects the exponent and accepts the multi-dot version because it only tests the set of characters.
- evidence: read
- severity: low
- fix: internal/site/figure/figure_test.go
- size: function
- cause: character whitelist substitutes for numeric syntax
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 9 findings, files read: 4 -->

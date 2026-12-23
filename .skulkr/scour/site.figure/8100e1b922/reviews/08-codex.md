## Preview artwork ignores the appearance of an opaque tinted menu
- where: internal/site/figure/figure.go:103 (iconHTML)
- scenario: On a light system, a menu using an opaque black tint and an asset with a dark variant shows the light-menu artwork in the preview. The native menu selects Dark Aqua for white ink and draws the dark-menu artwork. The reverse mismatch occurs on a dark system with an opaque white tint.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: design
- cause: Artwork selection uses the browser's system preference alone.
- confidence: sure

## A missing dynamic icon asset leaves a broken image in the preview
- where: internal/site/figure/figure.go:101 (iconHTML)
- scenario: In the documented templated asset form, a menu row resolves the asset name to `offline` when there is no offline.png. Swift's preview encoder sends the name, and the figure emits a broken image URL. The app's bundle lookup returns nil and the row has no icon.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: design
- cause: The figure checks inventory for dark variants only.
- confidence: sure

## Missing symbol validation rejects artwork for a submenu the preview never opens
- where: internal/site/figure/symbols.go:54 (MissingSymbols)
- scenario: A submenu with `enabled: false` contains a row using a valid SF Symbol with no Lucide stand-in yet. The renderer omits the disabled submenu's children, while validation walks those children and fails the entire docs build for an undrawn icon.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go
- size: function
- cause: Validation walks a larger tree than the renderer.
- confidence: sure

## A fully transparent dot still marks the status icon in the preview
- where: internal/site/figure/figure.go:73 (barHTML)
- scenario: A dot tint uses an opacity expression yielding zero when a job finishes. Native rendering skips cutting the gap and leaves the whole icon visible. The preview's dot has a transparent fill but still draws the opaque gray ring from the pseudo-element's box shadow.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: line
- cause: Dot decoration is emitted even at zero opacity.
- confidence: sure

## Long pill badges can wrap onto multiple lines
- where: internal/site/figure/figure.go:150 (withBadges)
- scenario: A multiword badge such as `Waiting for deployment approval` is shown on a narrow docs viewport. The inline-block pill has no nowrap rule, so its text can wrap when it is wider than the row. The native pill is drawn as a single image with the full text on one line.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: Pill text uses ordinary HTML whitespace and wrapping rules.
- confidence: sure

## CRLF line endings hide keys whose values are on the following line
- where: internal/site/figure/highlight.go:195 (endsKey)
- scenario: A docs recipe saved with CRLF includes the usual `app:` and `menu:` block keys. The fence extractor passes through the carriage returns, so the highlighter sees a carriage return after each colon and leaves both keys uncolored even though the YAML parser reads them as keys.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: line
- cause: Splitting on LF leaves CR in the token stream.
- confidence: sure

## Trailing spaces make a multiline plain scalar look like quoted YAML
- where: internal/site/figure/highlight.go:149 (highlighter.value)
- scenario: Write `- text: Say` with trailing spaces and follow it with a more deeply indented line containing `'hello'`. YAML folds the second line into the plain text, apostrophes included. The highlighter resets plain continuation because the trimmed token ends before the physical line end, so it colors the apostrophes as YAML quoting instead. The same reset can occur on any continuation line with trailing spaces.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: function
- cause: Continuation detection compares the trimmed token end to the untrimmed line length.
- confidence: sure

## Quoted mapping keys are highlighted as values
- where: internal/site/figure/highlight.go:157 (highlighter.quoted)
- scenario: An example uses `"text": "Deploy"` or a quoted key in a POST body. Both the mapping key and the value get the same string styling because the quote scanner commits its span before the mapping colon is classified.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: function
- cause: Quoted tokens are classified without checking their terminator.
- confidence: sure

## The number highlighter treats dotted version strings as numbers
- where: internal/site/figure/highlight.go:205 (isNumber)
- scenario: A recipe previews a post body such as `{version: 1.2.3, scale: 1e-2}`. The highlighter marks the version string as a number and leaves the numeric scale unmarked, despite YAML resolving the values the other way around.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: function
- cause: Number detection checks a character whitelist instead of scalar syntax.
- confidence: sure

## Colored menu icons fill a square instead of drawing a rounded patch
- where: internal/site/figure/figure.go:110 (iconHTML)
- scenario: The documented `shippingbox` icon with teal background renders as a full-size SVG over a square background in the preview. The native colored-icon renderer draws an inset glyph on a rounded patch, leaving visible padding around its strokes.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: function
- cause: The preview applies the background directly to an unpadded symbol wrapper.
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 10 findings, files read: 4 -->

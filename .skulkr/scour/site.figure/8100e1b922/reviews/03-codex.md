## An escaped quote can turn the rest of a YAML string into a comment
- where: internal/site/figure/highlight.go:107 (closingQuote)
- scenario: `text: "Say \" # still text"` is one YAML string. The scanner closes it at the escaped quote and highlights the hash and remainder as a comment.
- evidence: read
- severity: low
- size: function
- cause: double-quoted escape sequences ignored
- confidence: sure

## Colons in unquoted URLs are highlighted as YAML mapping delimiters
- where: internal/site/figure/highlight.go:84 (highlightValue)
- scenario: `http: https://example.com:8443/health` is a single URL scalar. The scanner paints `https` and `//example.com` as keys and both colons as punctuation.
- evidence: read
- severity: low
- size: function
- cause: colon treated as structural without checking scalar context
- confidence: sure

## An empty interpolated search placeholder turns the preview field into a blank row
- where: internal/site/figure/figure.go:157 (nodeHTML)
- scenario: A field uses `field: "{{search.out}}"` and that watch returns empty output. Swift emits a field with an empty placeholder and AppKit still draws its search control. The preview takes the ordinary action-row branch.
- evidence: read
- severity: medium
- fix: internal/preview/preview.go, internal/site/figure/figure.go
- size: design
- cause: placeholder contents used as the node discriminator
- confidence: sure

## Window and Swift actions get an empty command tooltip
- where: internal/site/figure/figure.go:240 (actionText)
- scenario: Hover Open Dashboard in the window recipe. Swift encodes the action as `window: open`, but the Go action drops the key and the tooltip reads `runs `. A Swift action follows the same path after its `swift: true` key is dropped.
- evidence: read
- severity: low
- fix: internal/preview/preview.go, internal/site/figure/figure.go
- size: function
- cause: action variants lost at JSON decode
- confidence: sure

## Disabled submenu rows still open in the preview
- where: internal/site/figure/figure.go:182 (nodeHTML)
- scenario: A submenu has children and `enabled: false`. AppKit disables its parent item. The preview gives it `row sub label` and `tabindex="0"`, so hovering or focusing the disabled row opens the submenu.
- evidence: read
- severity: medium
- size: function
- cause: enabled override affects appearance but not submenu interaction
- confidence: sure

## Strong menu tints leave the preview text in the default ink
- where: internal/site/figure/figure.go:31 (HTML)
- scenario: Set `tint: {color: "#111111", style: chip, menu: true, opacity: 1}`. The app switches the menu ink to white. The preview supplies only the background tint, leaving dark text on a nearly black menu when the site is in its light appearance.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go, internal/site/figure/tint.go, internal/site/assets/site.css
- size: function
- cause: menu tint emits background without contrast ink
- confidence: sure

## Artwork status icons lose their corner dot in the preview
- where: internal/site/figure/figure.go:87 (iconHTML)
- scenario: Set `app.icon: {asset: logo}` and `app.tint: red` with logo artwork present. Swift composites the dot onto the artwork. The preview emits a bare img, which cannot render the CSS ::after pseudo-element used for the dot.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go, internal/site/assets/site.css
- size: function
- cause: tint overlay attached to a replaced element
- confidence: sure

## An invalid dynamic badge background removes the preview outline
- where: internal/site/figure/tint.go:40 (cssColor)
- scenario: A badge uses an interpolated background and its data contains `#zzzzzz`. AppKit drops the invalid background and draws an outline. The preview regards the string as a color, skips the outline class, and sets white ink on an invalid CSS background.
- evidence: read
- severity: medium
- size: function
- cause: hex shape checked without validating digits
- confidence: sure

## YAML block scalar contents are highlighted as structure
- where: internal/site/figure/highlight.go:12 (HighlightYAML)
- scenario: Write a multiline menu label with `text: |-` and indented lines `Error: connection lost` and `# Retry from the menu`. Both lines are label text. The preview paints the first as a key-value pair and the second as a comment.
- evidence: read
- severity: low
- size: function
- cause: line scanner has no block scalar state
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 9 findings, files read: 4 -->

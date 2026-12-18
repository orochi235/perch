## A disabled submenu still opens in the docs preview
- where: internal/site/figure/figure.go:183 (nodeHTML)
- scenario: A submenu with visible children and `enabled: false` becomes a focusable `row sub label`. The site's hover and focus selectors still open it, while the Swift menu disables the parent item.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: enabled state affects the label class but not submenu interaction
- confidence: sure

## Window and Swift actions get an empty command tooltip
- where: internal/site/figure/figure.go:240 (actionText)
- scenario: The window recipe's `window: open` item has a nonnil action, but its tooltip says `runs ` instead of describing the window action. The Swift snapshot encodes window and Swift actions, but the Go action model drops both fields and the formatter falls through to an empty argv.
- evidence: read
- severity: medium
- fix: internal/preview/preview.go
- size: function
- cause: preview action model omits two encoded variants
- confidence: sure

## Accent tint recolors the whole preview glyph
- where: internal/site/figure/tint.go:32 (tintAttrs)
- scenario: The staging example's orange `accent` supplies the same whole-icon CSS color as `glyph`. The browser recolors every stroke of the stand-in, whereas the emitted app keeps the primary part in the menu bar's ink and only tints the secondary part.
- evidence: read
- severity: medium
- fix: internal/site/figure/symbols.go, internal/site/assets/site.css, internal/site/figure/symbols/
- size: design
- cause: stand-ins expose no secondary color layer
- confidence: sure

## Opaque tints keep the default ink on chips and menus
- where: internal/site/figure/tint.go:36 (tintAttrs)
- scenario: A black chip with opacity 1 renders the icon in the site's default ink. With `wrap: all` this also affects the badge, and with `menu: true` the dropdown rows keep their default ink as well. The Swift app uses contrasting white at that opacity. Default dark ink can disappear against the black patch.
- evidence: read
- severity: medium
- fix: internal/site/figure/figure.go, internal/site/assets/site.css
- size: function
- cause: tint markup carries patch color without contrasting ink
- confidence: sure

## Escaped double quotes terminate highlighting before the string ends
- where: internal/site/figure/highlight.go:107 (closingQuote)
- scenario: A valid YAML title such as `text: "Say \"hi\" #1"` closes its highlighted string at the first escaped quote. The remaining string contents are tokenized outside the string and can be colored as an inline comment.
- evidence: read
- severity: low
- fix:
- size: function
- cause: quote scanner ignores escapes
- confidence: sure

## A search field disappears when its placeholder resolves to empty
- where: internal/site/figure/figure.go:157 (nodeHTML)
- scenario: A field uses `field: "{{settings.data.placeholder}}"` and the declared string is empty in one state. The emitted Swift still constructs a search field, and its snapshot includes an empty field value. The HTML renderer draws an ordinary blank action row instead.
- evidence: read
- severity: medium
- fix: internal/preview/preview.go
- size: function
- cause: empty placeholder doubles as the field discriminator
- confidence: sure

## Dot tint vanishes on preview artwork
- where: internal/site/figure/figure.go:87 (iconHTML)
- scenario: Add `tint: teal` to the artwork recipe's app. The runtime draws a dot on the asset as documented. The preview emits an image element for the icon, and the site's dot selector uses an ::after pseudo-element on that replaced element, which cannot display the dot.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: function
- cause: dot decoration is attached to a replaced element
- confidence: sure

## Asset previews ignore dark artwork variants
- where: internal/site/figure/figure.go:87 (iconHTML)
- scenario: An artwork example ships both its base PNG and the documented `~dark.png` variant. The stylesheet switches the preview to dark mode, but the icon still loads the light PNG. The emitted app chooses the dark variant, which may be necessary for the artwork to read.
- evidence: read
- severity: low
- fix: internal/site/build.go
- size: function
- cause: one unconditional artwork URL
- confidence: sure

## Plain data-driven badges can get a background patch
- where: internal/site/figure/figure.go:132 (withBadges)
- scenario: A badge expression returns an object with `plain: true` and `bg: red`. Swift's plain-run renderer uses the foreground or secondary label color and ignores the background. The HTML applies a red background and derives white ink from it.
- evidence: read
- severity: low
- fix:
- size: line
- cause: plain runs use the pill color path
- confidence: sure

## Invalid expression colors are treated as valid preview colors
- where: internal/site/figure/tint.go:40 (cssColor)
- scenario: A badge's background expression resolves to `#zzzzzz`. Swift drops the color and draws an outline pill. The preview drops the outline class and derives white ink from the failed parse, while the browser discards the invalid background.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: hex colors checked for prefix and length only
- confidence: sure

## An apostrophe in an unquoted label starts a spurious quoted string
- where: internal/site/figure/highlight.go:77 (highlightValue)
- scenario: In `text: What's new # shown on update`, YAML parses the apostrophe as part of the label and the remainder after the hash as a comment. The highlighter treats the apostrophe as the start of a quoted value and colors the rest of the line as a string.
- evidence: read
- severity: low
- fix:
- size: function
- cause: quotes are recognized inside plain scalars
- confidence: sure

## Plain scalar URLs and port strings are colored as mappings
- where: internal/site/figure/highlight.go:94 (highlightValue)
- scenario: The valid block value `http: https://example.com` highlights `https` as a key and its colon as punctuation. YAML parses the complete URL as one scalar. A label containing `localhost:8080` has the same problem.
- evidence: read
- severity: low
- fix:
- size: function
- cause: colon handling ignores scalar and flow context
- confidence: sure

## Block scalar contents are highlighted as YAML structure
- where: internal/site/figure/highlight.go:17 (HighlightYAML)
- scenario: A valid `text: |-` label with an indented line `Status: ready` and a line beginning with `#` displays those lines as mapping syntax and a comment. Both lines are literal label text in the parsed spec.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: function
- cause: line scanner has no block scalar state
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 13 findings, files read: 4 -->

## A dark tinted dropdown uses the light artwork on a light desktop
- where: internal/site/figure/figure.go:100 (iconHTML)
- scenario: Give a menu item an asset with a ~dark.png companion and use an opaque dark chip with menu: true on a light desktop. The preview's picture selects by prefers-color-scheme alone and draws the light asset on the dark patch. The app chooses the artwork against the menu it is drawn on, including the tint.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: artwork selection ignores the dropdown tint
- confidence: sure

## A subtitle pushes the submenu arrow onto the wrong line
- where: internal/site/figure/figure.go:205 (nodeHTML)
- scenario: Give a submenu opener a subtitle. The subtitle is a block, and the absolutely positioned arrow has a right offset but no vertical offset. Emitting it after the subtitle places its static vertical position below the subtitle instead of alongside the primary label. Both enabled and disabled submenu paths use that order.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: line
- cause: submenu arrow relies on static vertical positioning
- confidence: sure

## Trailing spaces end syntax highlighting for a continued plain scalar
- where: internal/site/figure/highlight.go:149 (highlighter.value)
- scenario: End a line with `text: Say  ` (two spaces after Say) and continue it on an indented line with the literal words `'hello' today`. YAML folds those words into the plain value. plainEnd trims the spaces, so the highlighter clears its continuation flag and colors 'hello' as separate YAML quoting. The same check in line loses continuation after a middle line ending in spaces.
- evidence: read
- severity: low
- fix:
- size: function
- cause: trimmed token end used as physical line end
- confidence: sure

## A missing dynamic artwork file draws a broken image in the preview
- where: internal/site/figure/figure.go:100 (iconHTML)
- scenario: A documented `icon: {asset: "{{it.icon}}"}` resolves to `pending` in a sample row, and no pending.png ships. The build skips static validation of that expression. The app omits the missing icon, while the preview emits an img requesting pending.png and reserves a broken image beside the label.
- evidence: read
- severity: medium
- fix: internal/site/build.go
- size: design
- cause: artwork inventory records dark variants only
- confidence: sure

## A disabled submenu can fail the site build over a symbol the preview never draws
- where: internal/site/figure/symbols.go:54 (MissingSymbols)
- scenario: Set `enabled: false` on an opener whose submenu contains a legitimate SF Symbol without a Lucide stand-in. nodeHTML draws the disabled opener and omits its children. MissingSymbols still descends into those children and previewJob.run aborts before the figure can be drawn.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: symbol collection walks inaccessible submenu children
- confidence: sure

## The chip remains visibly tinted over the open-menu selection
- where: internal/site/figure/figure.go:66 (barHTML)
- scenario: Preview a chip tint at full opacity while its dropdown is displayed. The figure still paints the tint on the icon or wrapped badge and uses the opaque chip's contrast ink. The real app makes the chip clear while the dropdown is open and switches back to menu-bar ink, with the chip spacing retained.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: function
- cause: the figure uses closed-menu chip styling in an open-menu state
- confidence: sure

## A fully transparent dot still puts a halo over the icon
- where: internal/site/figure/tint.go:39 (tintAttrs)
- scenario: Set dot opacity to 0, for example when a CEL condition says the service is healthy. CSS makes the dot fill transparent but still paints the opaque box shadow from .tint-dot .dotted::after. The Swift renderer keeps the underlying icon whole at zero opacity.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: dot halo is independent of dot visibility
- confidence: sure

## Colored menu symbols fill the patch instead of sitting inside it
- where: internal/site/figure/figure.go:109 (iconHTML)
- scenario: Use `icon: {symbol: shippingbox, bg: teal}` on a row. The figure sets the background on the same square whose SVG is forced to 100% width and height. The patch is square and the glyph is nearly edge to edge, whereas the app draws a rounded patch and explicitly shrinks and centers the glyph within it.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: function
- cause: colored-symbol markup does not distinguish the patch from an ordinary symbol
- confidence: sure

## Quoted YAML mapping keys are colored as values
- where: internal/site/figure/highlight.go:104 (highlighter.value)
- scenario: Write `"text": Ready` or `{"text":"Ready"}` in a menu example. Both are ordinary string keys accepted by YAML, but the highlighter marks the key with the string class. The plain spelling `text` receives the key class.
- evidence: read
- severity: low
- fix:
- size: function
- cause: quoted token is emitted before classifying the following colon
- confidence: sure

## The preview omits the search field's magnifier
- where: internal/site/figure/figure.go:184 (nodeHTML)
- scenario: Use the documented `field: ""` with a run action. The preview emits an empty bordered span, while the app uses NSSearchField and displays its magnifier even without a placeholder.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: function
- cause: field markup draws only placeholder text
- confidence: sure

## YAML numeric highlighting mistakes exponents and punctuation for each other
- where: internal/site/figure/highlight.go:205 (isNumber)
- scenario: Write a numeric `opacity: 1e-1` or a row with the plain text `...`. YAML reads the former as a number and the latter as a string when used after `text:`. The highlighter leaves the exponent uncolored and applies the number class to the ellipsis.
- evidence: read
- severity: low
- fix:
- size: function
- cause: digit and punctuation whitelist replaces numeric parsing
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 11 findings, files read: 4 -->

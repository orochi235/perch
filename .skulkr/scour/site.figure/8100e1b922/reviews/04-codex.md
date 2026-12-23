## Hidden submenu icons can block the documentation build
- where: internal/site/figure/symbols.go:52 (MissingSymbols)
- scenario: A documented submenu with enabled: false contains a valid SF Symbol without a Lucide stand-in → nodeHTML omits the entire child menu, but MissingSymbols still walks it and the site build fails for artwork it would never draw.
- evidence: read
- severity: medium
- fix: internal/site/figure/symbols.go
- size: line
- cause: symbol collection descends into submenus the renderer prunes
- confidence: sure

## Search field previews omit the magnifier
- where: internal/site/figure/figure.go:184 (nodeHTML)
- scenario: The documented Search GitHub field, or a field with an empty placeholder, renders as a plain outlined box in the preview → the app's search field visibly identifies itself with a magnifier even without placeholder text.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: function
- cause: field markup emits placeholder text alone
- confidence: sure

## Transparent dots still erase part of the preview icon
- where: internal/site/figure/figure.go:76 (barHTML)
- scenario: Set a dot tint's opacity to 0, or use a tint color such as "#ff000000" → the dot fill becomes transparent, but the preview still draws its opaque outline over the icon. The app skips drawing and cutting out the dot at zero opacity.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: line
- cause: dot markup checks style without checking alpha
- confidence: sure

## Quoted YAML keys are highlighted as values
- where: internal/site/figure/highlight.go:100 (highlighter.value)
- scenario: A documentation example writes 'text': "Quit" or {"text":"Quit", "quit":true} → the parser sees mapping keys, but the highlighter assigns the same string styling to both keys and values. Unquoted spellings of those keys receive key styling.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: function
- cause: quoted scalars are emitted before checking their mapping role
- confidence: sure

## Trailing spaces break multiline plain-scalar highlighting
- where: internal/site/figure/highlight.go:149 (highlighter.value)
- scenario: In a doc example a text: value ends its first line with a space and continues on an indented line containing just true → YAML folds both lines into one string, but the preview colors true as a separate boolean. Removing the trailing space restores scalar highlighting.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: line
- cause: continuation compares a trimmed token end with the untrimmed line length
- confidence: sure

## Run tooltips flatten distinct argument lists
- where: internal/site/figure/figure.go:292 (actionText)
- scenario: Compare run: [echo, "hello world"] with run: [echo, hello, world] → both tooltips say "runs echo hello world" even though the app passes one argument in the first row and two in the second. The same flattening hides empty arguments and affects labels interpolated into a single argument.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: function
- cause: argv is joined without quoting argument boundaries
- confidence: sure

## Preview artwork ignores the tinted menu's appearance
- where: internal/site/figure/figure.go:103 (iconHTML)
- scenario: On a light system, use an opaque dark menu tint and put a menu icon with both PNG variants in that menu → the app selects dark Aqua and draws the dark variant, while the preview's picture still selects the light PNG using the reader's system preference. The mismatch also applies inside submenus.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: function
- cause: image selection follows the system media query alone
- confidence: sure

## Missing dynamic artwork shows a broken image in the preview
- where: internal/site/figure/figure.go:102 (iconHTML)
- scenario: An each row uses {asset: "{{it.icon}}"} and a sample resolves it to a nonempty name without a PNG → the documented runtime behavior is no icon, but the preview emits an image pointing to a nonexistent file. A broken image request and the icon element's spacing replace the app's iconless row.
- evidence: read
- severity: low
- fix: internal/site/build.go
- size: design
- cause: renderer receives dark-variant names without an inventory of base assets
- confidence: sure

## YAML numeric highlighting mistakes IP addresses for numbers
- where: internal/site/figure/highlight.go:205 (isNumber)
- scenario: A YAML run list includes the unquoted address 192.168.1.1 → the argument is a string but is colored as a number. Conversely, a valid numeric spelling like 1e-1 in an opacity setting has no numeric highlighting.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: function
- cause: character whitelist substitutes for numeric syntax
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 9 findings, files read: 4 -->

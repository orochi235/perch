## A zero-opacity dot still obscures the preview icon
- where: internal/site/figure/figure.go:75 (barHTML)
- scenario: A dot tint whose opacity expression resolves to 0 still gets the dotted wrapper. The stylesheet draws its opaque surrounding ring even when the dot fill is transparent. Swift's Tint.dot checks alpha > 0 before cutting a gap and leaves the icon whole at zero.
- evidence: read
- severity: medium
- size: line
- cause: dot decoration ignores opacity
- confidence: sure

## Menu artwork ignores the appearance selected by opaque menu tint
- where: internal/site/figure/figure.go:103 (iconHTML)
- scenario: On a light system, an opaque dark menu tint with a white ink choice draws the light variant of a menu asset in the preview. MenuGlass selects darkAqua in the emitted app, and the asset draws its dark variant against that menu. A pale opaque tint on a dark system reverses the mismatch. The status bar and the dropdown can need different variants within the same frame.
- evidence: read
- severity: medium
- size: function
- cause: asset source follows reader preference alone
- confidence: sure

## Trailing spaces disable highlighting rules for a continued plain scalar
- where: internal/site/figure/highlight.go:149 (highlighter.value)
- scenario: In a menu item with a first line of `  - text: What's new  ` and a more-indented continuation of `    'today' and tomorrow`, YAML treats the apostrophes as literal text. plainEnd trims the two trailing spaces, so the highlighter clears continuation state and colors `'today'` as a quoted YAML string. The same issue occurs after a continuation line at line 62.
- evidence: read
- severity: low
- size: function
- cause: trimmed scalar end used as physical line end
- confidence: sure

## An empty block scalar makes the highlighter swallow the next key
- where: internal/site/figure/highlight.go:40 (highlighter.line)
- scenario: In `menu:\n  - text: |\n    open: https://example.com`, the block scalar is empty and open is the next item key. The highlighter sets the scalar's indentation to the key's indentation and renders open as scalar text. Later keys at the same indentation are swallowed too.
- evidence: read
- severity: low
- size: line
- cause: auto-indent established before checking dedent
- confidence: sure

## Quoted mapping keys are colored as string values
- where: internal/site/figure/highlight.go:99 (highlighter.value)
- scenario: A spec using `"app":` or `app: {"name": demo, ...}` has the same keys as the unquoted form, but the highlighter always emits quoted tokens with the string class and never reclassifies them when it sees the mapping colon.
- evidence: read
- severity: low
- size: function
- cause: quotes classified before mapping role is known
- confidence: sure

## CRLF hides empty-valued mapping keys from the highlighter
- where: internal/site/figure/highlight.go:14 (HighlightYAML)
- scenario: A recipe fence saved with CRLF has `app:\r\n` and other block mapping keys. Fence extraction splits on LF, and the highlighter sees a carriage return after the colon. endsToken rejects it, leaving the entire app line plain, while the YAML parser reads a mapping key.
- evidence: read
- severity: low
- size: line
- cause: carriage return kept in token input
- confidence: sure

## Hidden submenu symbols can prevent the site from building
- where: internal/site/figure/symbols.go:57 (MissingSymbols)
- scenario: A valid disabled submenu has a child with an SF Symbol whose look-alike has not been added. Preview.swift encodes the children, and nodeHTML deliberately omits them because the submenu cannot open. MissingSymbols still walks those children and build.go rejects the page for artwork it will never draw.
- evidence: read
- severity: medium
- size: line
- cause: symbol discovery ignores submenu visibility
- confidence: sure

## The preview omits the search field's magnifier
- where: internal/site/figure/figure.go:184 (nodeHTML)
- scenario: The documented Search GitHub field is rendered as a rectangular placeholder alone. The emitted app uses NSSearchField with a magnifier, including when the placeholder is empty. No icon or equivalent marker is rendered in the preview field.
- evidence: read
- severity: low
- size: function
- cause: field markup renders only placeholder text
- confidence: sure

## Run tooltips erase argument boundaries
- where: internal/site/figure/figure.go:292 (actionText)
- scenario: A menu action with `run: [open, "Quarterly Report.pdf"]` produces the same tooltip as `run: [open, Quarterly, Report.pdf]`, though the emitted app passes one path in the first case and two in the second. Empty arguments are similarly invisible in the space-joined text.
- evidence: read
- severity: low
- size: line
- cause: argv flattened without quoting
- confidence: sure

## The highlighter assigns number styling to punctuation and misses scientific notation
- where: internal/site/figure/highlight.go:205 (isNumber)
- scenario: The ordinary menu label `text: ...` is colored as a number because the classifier accepts any nonempty run of dots and hyphens. A numeric `size: 1.3e1` is left plain because the classifier rejects exponent markers.
- evidence: read
- severity: low
- size: function
- cause: character whitelist substituted for numeric syntax
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 10 findings, files read: 4 -->

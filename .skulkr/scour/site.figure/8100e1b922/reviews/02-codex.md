## Disabled submenu rows still open in the preview
- where: internal/site/figure/figure.go:182 (nodeHTML)
- scenario: Give a row with visible submenu items `enabled: false`. The preview adds the disabled label class but also emits the submenu trigger and tab stop. The stylesheet opens it on hover or focus, while the disabled AppKit row cannot open it.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: enabled override only controls row coloring
- confidence: sure

## YAML highlighter mistakes URL values for mapping keys
- where: internal/site/figure/highlight.go:94 (highlightValue)
- scenario: The window example uses `url: http://localhost:4747/`. The preview colors `http` and `//localhost` as keys because it treats every colon as a mapping delimiter, even inside a plain scalar.
- evidence: read
- severity: low
- fix:
- size: function
- cause: colon detection ignores scalar boundaries
- confidence: sure

## YAML highlighter starts a comment inside an escaped quoted string
- where: internal/site/figure/highlight.go:107 (closingQuote)
- scenario: A menu label written as `text: "Say \"hello #1\""` is a single YAML string. The preview ends its string span at the first escaped quote and colors the suffix starting at `#1` as a comment.
- evidence: read
- severity: low
- fix:
- size: function
- cause: quote scanning ignores escapes
- confidence: sure

## Window and Swift tooltips describe nonexistent shell commands
- where: internal/site/figure/figure.go:240 (actionText)
- scenario: Render the documented Open Dashboard row with `window: open`, or a row invoking a Swift method. Preview.swift emits a window verb or a Swift flag, which the Go Action drops. The tooltip says only “runs ” instead of describing the window operation or Swift call.
- evidence: read
- severity: medium
- fix: internal/preview/preview.go
- size: function
- cause: incomplete action decoding and formatting
- confidence: sure

## Search fields disappear when their placeholder resolves to empty
- where: internal/site/figure/figure.go:157 (nodeHTML)
- scenario: A field whose placeholder is interpolated from a watch returns an empty string in one state. AppKit still constructs a FieldItem, but the preview renders a blank ordinary action row.
- evidence: read
- severity: medium
- fix: internal/preview/preview.go
- size: design
- cause: empty placeholder used as node discriminator
- confidence: sure

## Plain badges from data acquire a background in the preview
- where: internal/site/figure/figure.go:130 (withBadges)
- scenario: A badge list expression supplies a nonempty text, `plain: true` and a shared `bg: teal` from a shaped list, as supported by the badge emitter. AppKit's plain run ignores bg and defaults to secondary text ink. The preview paints the background and derives black or white ink from it.
- evidence: read
- severity: low
- fix:
- size: line
- cause: pill color logic also applied to plain runs
- confidence: sure

## Invalid six-character hex digits disable the badge outline
- where: internal/site/figure/tint.go:44 (cssColor)
- scenario: A data-derived badge background contains a typo such as `#12cdex`. AppKit rejects it and draws the outline. The preview treats it as present, skips the outline, and derives fallback ink from a failed parse even though the browser rejects the background.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: checks hex length and prefix without validating digits
- confidence: sure

## Strong menu tints keep the normal text color
- where: internal/site/figure/figure.go:32 (HTML)
- scenario: In the light appearance, set a black chip tint with `menu: true` and opacity 1. The preview makes the menu and submenus black but leaves their text in the normal dark ink. The documented app uses white ink on the opaque tint.
- evidence: read
- severity: medium
- fix: internal/site/figure/tint.go, internal/site/assets/site.css
- size: function
- cause: menu tint markup carries only the background color
- confidence: sure

## Accent tint recolors the entire preview glyph
- where: internal/site/figure/figure.go:59 (barHTML)
- scenario: Use a single-part SF Symbol with `style: accent`. The app leaves the symbol in normal ink because it has no secondary part. The preview applies the same full-glyph tint as `glyph` because both use a single inherited SVG color.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css, internal/site/figure/symbols.go
- size: design
- cause: no distinction between primary and secondary symbol parts
- confidence: sure

## Block scalar text is highlighted as separate YAML syntax
- where: internal/site/figure/highlight.go:18 (HighlightYAML)
- scenario: A menu title uses a folded scalar with indented lines `Status: ready` and `#1 job pending`. Both lines are string content. The preview colors the first as a key and the second as a comment.
- evidence: read
- severity: low
- fix:
- size: function
- cause: line scanner does not track block scalar context
- confidence: sure

## Menu previews omit the checkmark column on ordinary rows
- where: internal/site/figure/figure.go:168 (nodeHTML)
- scenario: Render the documented LaunchAgent menu containing Stop and Start Worker at Login. AppKit reserves the same checkmark column for both rows, while the preview inserts checkmark space only for the toggle. The two text labels start at different positions, and the renderer cannot show the effect of `gutter: false` on the menus where that setting is allowed.
- evidence: read
- severity: low
- fix: internal/preview/preview.go, internal/backend/swiftappkit/runtime/Preview.swift, internal/site/assets/site.css
- size: design
- cause: gutter represented by individual toggle marks instead of menu layout
- confidence: sure

## Apostrophes in plain YAML labels swallow trailing comments
- where: internal/site/figure/highlight.go:77 (highlightValue)
- scenario: Write `text: Don't Start at Login # shown for disabled jobs`. The apostrophe is part of a plain scalar and the hash starts a comment. The preview starts a quoted string at the apostrophe and colors the comment as string content.
- evidence: read
- severity: low
- fix:
- size: function
- cause: quote handling ignores whether a scalar already started
- confidence: sure

## Badge symbols stay the same size when the row font grows
- where: internal/site/figure/figure.go:128 (withBadges)
- scenario: Render a 26-point row with a pill containing a symbol and text. AppKit scales the symbol to the badge font's cap height, while the preview grows the pill and text but holds the glyph at 8px.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: fixed pixel dimensions for pill glyphs
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 13 findings, files read: 4 -->

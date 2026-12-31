## Status badges with only line breaks leave a visible gap in the preview
- where: internal/site/figure/figure.go:94 (barHTML)
- scenario: Set a status badge expression to a string containing only a newline. The emitted Swift encodes the raw badge for the preview, which emits a badge span and reserves a flex gap. The running app calls StatusButton.oneLine before painting and omits the badge entirely.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: line
- cause: preview tests the badge before normalizing it
- confidence: sure

## An inline YAML document start hides the highlighting of the root mapping
- where: internal/site/figure/highlight.go:168 (line)
- scenario: A YAML fence starts with `--- {app: {name: demo, id: dev.example.demo, icon: circle, interval: 5s}}`. The parser sees a document marker followed by a flow mapping. The highlighter recognizes only a whole-line marker, so its plain scan consumes the marker and opening brace with the first key and never enters flow mode.
- evidence: read
- severity: low
- fix:
- size: function
- cause: document marker recognized by whole-line equality
- confidence: sure

## An anchored key can turn literal text into a highlighted comment
- where: internal/site/figure/highlight.go:215 (value)
- scenario: A snippet contains `&key text: |` followed by an indented line `  # queued jobs`. YAML treats that line as literal content. The highlighter uses the column of `text` after the anchor as the parent indentation and closes the block before the two-space-indented content, coloring the literal as a comment.
- evidence: read
- severity: low
- fix:
- size: function
- cause: key token offset used as block indentation
- confidence: sure

## A preview run command quotes a leading environment assignment as a command name
- where: internal/site/figure/figure.go:337 (commandLine)
- scenario: A menu item has `run: ["GREETING=hello world", printenv, GREETING]`. The app sets GREETING and runs printenv. The tooltip displays `'GREETING=hello world' printenv GREETING` as shell syntax, where quoting the whole assignment makes the shell try to run a command named GREETING=hello world.
- evidence: read
- severity: low
- fix:
- size: function
- cause: assignment prefixes rendered as ordinary arguments
- confidence: sure

## Strongly tinted menus change their text color while keeping the opposite background appearance
- where: internal/site/figure/figure.go:48 (HTML)
- scenario: In dark mode, preview a menu tinted with `{color: "#777777", opacity: 0.6, menu: true}`. The preview selects black ink, then composites the 60% gray over its dark menu background. Black text has poor contrast on the resulting dark gray, especially for disabled rows. The running app switches the menu appearance to Aqua when it picks black ink, so the underlying glass is light.
- evidence: read
- severity: medium
- fix: internal/site/assets/site.css
- size: function
- cause: tint appearance applied to foreground and artwork only
- confidence: sure

## A wider dark icon variant changes the preview's layout
- where: internal/site/figure/figure.go:121 (iconHTML)
- scenario: Provide a square light PNG and a wider dark variant for the same icon. The app centers and fits the dark image into the light icon's dimensions. The preview sets only the height and uses the selected image's intrinsic width, shifting the status badge or the menu label when the reader switches appearance. The forced-dark path does the same.
- evidence: read
- severity: low
- fix: internal/site/build.go, internal/site/assets/site.css
- size: design
- cause: dark image determines the icon box
- confidence: sure

## A plain badge inherits bold row weight in the preview
- where: internal/site/figure/figure.go:158 (withBadges)
- scenario: Add a plain count badge to a row with `weight: bold`. The preview's run span inherits bold from the row, while the app draws Badges.run with the label's point size and a regular-weight monospaced-digit font.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: plain runs inherit the label's font weight
- confidence: sure

## Explicit YAML mapping keys lose their key highlighting
- where: internal/site/figure/highlight.go:242 (value)
- scenario: A YAML fence uses `? text` followed by `: Quit` on the next line. The YAML parser identifies `text` as a mapping key at column 3. The scanner treats `? text` as one plain token starting at column 1, so it never uses the parser's key classification.
- evidence: read
- severity: low
- fix:
- size: function
- cause: explicit key indicator scanned as scalar text
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 8 findings, files read: 4 -->

## A dynamic menu icon that resolves to an unknown SF Symbol aborts the docs build
- where: internal/site/figure/symbols.go:53 (MissingSymbols)
- scenario: A documented templated menu icon resolves to "not.a.symbol" in one state. AppKit draws the row without an icon, but Preview.swift encodes the requested name and MissingSymbols rejects the page for lacking a Lucide stand-in. Menu icons that AppKit omits should not require stand-ins. A valid SF Symbol that AppKit draws should still require one.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: function
- cause: missing-symbol validation sees requested menu icons before AppKit lookup
- confidence: sure

## A newline-only status badge adds a gap to the preview
- where: internal/site/figure/figure.go:94 (barHTML)
- scenario: A status badge expression produces a newline from a watch result, for example a command that prints a blank line. The preview encoder preserves it and barHTML emits a badge flex child and its gap. StatusItemFace.paint calls oneLine and removes all the blank lines, leaving the icon alone. With wrap: all the extra gap also makes the preview chip wider.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: line
- cause: preview serializes the status badge before display normalization
- confidence: sure

## Bodyless POST tooltips describe an empty object of the verb
- where: internal/site/figure/figure.go:316 (actionText)
- scenario: A documented post action with only a url sends a request without a body. The tooltip reads "posts  to https://example.com/refresh" because it interpolates the empty body into the body-bearing sentence. It should identify the POST and its target directly.
- evidence: read
- severity: low
- fix:
- size: line
- cause: a body-bearing description is used for both POST variants
- confidence: sure

## The YAML highlighter colors ordinary separator text as a special value
- where: internal/site/figure/highlight.go:74 (class)
- scenario: A row with text: separator displays its literal label in the app, but the YAML figure colors the word like a structural - separator item or a YAML number. The classifier matches the scalar value everywhere, including text fields and run argument lists. Ordinary string values should remain plain text.
- evidence: read
- severity: low
- fix:
- size: function
- cause: separator classification ignores the scalar's location
- confidence: sure

## Run tooltips turn environment settings with spaces into command names
- where: internal/site/figure/figure.go:334 (commandLine)
- scenario: A menu action with run: ["DISPLAY_NAME=Build Server", /usr/bin/printenv, DISPLAY_NAME] sets DISPLAY_NAME and prints its value. Runtime.swift consumes that first element as an environment setting. The tooltip's shell form begins with 'DISPLAY_NAME=Build Server', which a shell takes as the command name because the assignment syntax itself is quoted. The shell form should preserve the setting and quote its value.
- evidence: read
- severity: low
- fix:
- size: function
- cause: command and environment prefix are formatted as ordinary arguments
- confidence: sure

## A YAML document marker on the same line as a flow mapping disrupts highlighting
- where: internal/site/figure/highlight.go:168 (highlighter.line)
- scenario: A complete spec written as a flow mapping after the YAML document marker, such as '--- {app: {name: fleet, id: dev.example.fleet, icon: tray, interval: 5s}}', parses as a mapping. The scanner misses the marker because the line also contains the mapping, scans '--- {app' as one plain token, and misses the opening flow brace and the app key's class. Markers followed by whitespace need to be consumed separately from the YAML following them.
- evidence: read
- severity: low
- fix:
- size: function
- cause: document-marker detection requires a whole-line match
- confidence: sure

## Dark artwork can change the width of the preview's icon slot
- where: internal/site/figure/figure.go:113 (iconHTML)
- scenario: A recipe ships a square light icon and a wider dark variant. AppKit allocates the light icon's size and fits the dark artwork into it. The preview switches the actual image source while keeping CSS height fixed and width automatic. The wider dark image grows the row's icon slot and shifts the label or badge when the appearance changes.
- evidence: read
- severity: low
- fix: internal/site/build.go, internal/site/assets/site.css
- size: design
- cause: browser image dimensions follow the selected source instead of the light artwork slot
- confidence: sure

## Strong menu tint forces the ink while leaving the opposite appearance underneath
- where: internal/site/figure/figure.go:47 (HTML)
- scenario: A dark-mode reader opens a recipe preview using menu: true, color "#777777" and opacity 0.6. The tint chooses black ink, as AppKit does, but the preview layers the translucent gray over its dark-mode menu background, making the already dim secondary text difficult to read. MenuGlass chooses a light appearance for the whole menu at this threshold, including its submenus. The preview needs to carry that appearance through to its menu background.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: function
- cause: the forced appearance only reaches the ink and artwork selection
- confidence: sure

## Files read
internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 8 findings, files read: 4 -->

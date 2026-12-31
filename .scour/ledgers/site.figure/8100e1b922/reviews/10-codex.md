## A newline-only status badge still takes space in the preview
- where: internal/site/figure/figure.go:95 (barHTML)
- scenario: A status rule uses a JSON watch's string field as its badge, and the docs state supplies a value containing only a newline. The app normalizes it to an empty badge in StatusButton.oneLine. The preview sees a nonempty string and emits an empty-looking flex child, so the status item still reserves a gap for a badge.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: line
- cause: the frame serializes the badge before applying StatusButton.oneLine
- confidence: sure

## A comment immediately after a flow separator is read as YAML content
- where: internal/site/figure/highlight.go:196 (highlighter.value)
- scenario: A valid flow argv spans two lines, with `run: [echo,# the closing ] is below` followed by `  "hello"]`. yaml.v3 consumes everything after the hash as a comment. The highlighter requires whitespace immediately before the hash, so it treats the comment's bracket as punctuation and ends the flow collection on the wrong line.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: function
- cause: the comment test ignores scanner token boundaries after flow punctuation
- confidence: sure

## Colons in flow-list arguments are highlighted as mapping separators
- where: internal/site/figure/highlight.go:293 (endsKey)
- scenario: Enter `run: [echo, ready:]` in a docs example. yaml.v3 reads the second argv entry as the plain string `ready:`, but the highlighter colors its colon as mapping punctuation because it is followed by a closing bracket. The example visually presents punctuation as YAML structure even though it belongs to the command argument.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: function
- cause: the plain scalar end rule accepts flow delimiters after a colon where yaml.v3 requires whitespace or end of input
- confidence: sure

## Quoting an environment value turns the command tooltip into a different command
- where: internal/site/figure/figure.go:334 (commandLine)
- scenario: An item runs `["GREETING=hello world", /usr/bin/printenv, GREETING]`. Watcher.run sets GREETING for printenv. The tooltip renders `'GREETING=hello world' /usr/bin/printenv GREETING`, which a shell reads as a command named GREETING=hello world. The assignment name and equals sign need to stay outside the quotes for the shell notation to express the same operation.
- evidence: read
- severity: low
- fix: internal/site/figure/figure.go
- size: function
- cause: leading environment assignments are quoted as ordinary arguments
- confidence: sure

## Dark artwork can change a preview's icon width
- where: internal/site/figure/figure.go:113 (iconHTML)
- scenario: A documented icon pair has a square light PNG and a wide dark PNG. AppKit keeps the light image's dimensions and fits the dark artwork inside that fixed rectangle. The preview uses each source's own aspect ratio at the same CSS height, so switching appearance changes the icon width and shifts the label or status badge.
- evidence: read
- severity: low
- fix: internal/site/build.go, internal/site/assets/site.css
- size: design
- cause: the preview keeps file presence without retaining the light artwork's aspect ratio
- confidence: sure

## Document markers followed by content swallow the first YAML key
- where: internal/site/figure/highlight.go:168 (highlighter.line)
- scenario: A docs snippet begins `--- {text: Quit, quit: true}` or `--- app: {name: Example}`. yaml.v3 recognizes the document marker and the mapping that follows. The highlighter only checks for a marker on a line by itself, so the default scalar scanner absorbs the marker and the first key into one uncolored token.
- evidence: read
- severity: low
- fix: internal/site/figure/highlight.go
- size: function
- cause: document markers are matched against the whole line
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 6 findings, files read: 4 -->

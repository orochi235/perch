## Status preview skips the runtime's badge whitespace normalization

- where: internal/site/figure/figure.go:94 (barHTML)
- scenario: A status badge expression returns just a newline, such as a count command whose fixture supplies a blank line. StatusButton.oneLine drops the empty lines and the app draws no badge. Preview.swift serializes the raw badge and barHTML emits a badge span anyway, leaving spacing by the icon. Unicode line separators inside a badge are also passed to HTML instead of being converted to spaces as in the app.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: line
- cause: preview consumes the unnormalized badge
- confidence: sure

## Run tooltips turn environment assignments with spaces into command names

- where: internal/site/figure/figure.go:334 (commandLine)
- scenario: A menu action `run: ["MESSAGE=hello world", /usr/bin/printenv, MESSAGE]` passes spec validation and the runtime sets MESSAGE for printenv. The tooltip gives the shell form `'MESSAGE=hello world' /usr/bin/printenv MESSAGE`. Quoting the entire first word makes a shell try to run a command named MESSAGE=hello world. The assignment name and equals sign must remain outside the quotes, or the tooltip must represent the environment separately.
- evidence: read
- severity: low
- fix: same file
- size: function
- cause: environment assignments formatted as ordinary arguments
- confidence: sure

## Dynamic artwork previews can show a file the app refuses to draw

- where: internal/site/figure/figure.go:220 (nodeHTML)
- scenario: A docs recipe ships `build.pass.png` and uses `icon: {asset: "{{it.image}}"}` with a fixture resolving to `build.pass`. The build checks the dynamic asset only once its name is known at runtime, where MenuIcon.asset rejects periods. The website checks only the basename inventory and draws the image beside the item anyway.
- evidence: read
- severity: low
- fix: internal/site/build.go
- size: function
- cause: inventory lookup omits asset-name validation
- confidence: sure

## Inline YAML document starts hide the structure of the opening mapping

- where: internal/site/figure/highlight.go:168 (line)
- scenario: A YAML fence begins with `--- {text: "Quit", quit: true}`. The YAML decoder sees two keys and a boolean, but the scanner recognizes document-start punctuation only when it occupies the entire line. It consumes `--- {text` as a single unclassified scalar and never enters flow mode, losing highlighting for the mapping and its values.
- evidence: read
- severity: low
- fix: same file
- size: function
- cause: document marker matched against the entire line
- confidence: sure

## Explicit YAML mapping keys lose their key highlighting

- where: internal/site/figure/highlight.go:241 (value)
- scenario: A YAML fence uses an explicit key, with `? text` followed by `: Quit` on the next line. The decoder classifies text as a key starting after the question mark. The scanner consumes the question mark and text as one scalar starting at column one, so it never finds that key's parser classification.
- evidence: read
- severity: low
- fix: same file
- size: function
- cause: explicit key indicator treated as scalar text
- confidence: sure

## Menu label previews collapse intentional spaces inside labels

- where: internal/site/figure/figure.go:218 (nodeHTML)
- scenario: A menu row uses `text: "Build    Passing"`, for example to line up a status column. Swift passes the string to the AppKit title without collapsing those spaces, but the site emits text under the default HTML whitespace rules and shows only one space.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: default browser whitespace collapsing
- confidence: sure

## Plain badges inherit label weight in the preview

- where: internal/site/figure/figure.go:158 (withBadges)
- scenario: An item uses `weight: bold` and a plain numeric badge. Badges.run in the app draws the badge at the label's point size with a regular-weight monospaced-digit font. The preview assigns the badge a run class that enables tabular digits but inherits the row's bold weight, so the count is bold as well.
- evidence: read
- severity: low
- fix: internal/site/assets/site.css
- size: line
- cause: plain badge weight inherits from the row
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 7 findings, files read: 4 -->

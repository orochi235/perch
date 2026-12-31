## Status previews reserve badge space for text the app removes
- where: internal/site/figure/figure.go:94 (barHTML)
- scenario: A documented status badge expression reads a watch's whitespace-only multiline output, for example an HTTP response containing " \n ". Swift's StatusButton.oneLine trims the lines and returns an empty string, so the app draws only the icon. The figure uses the unnormalized Face.Badge and adds a badge flex child, leaving a gap and widening a chip with wrap: all.
- evidence: read
- severity: low
- fix:
- size: function
- cause: badge presence tested before line normalization
- confidence: sure

## A run action tooltip quotes environment assignments as command names
- where: internal/site/figure/figure.go:334 (commandLine)
- scenario: A menu action uses run: ["MESSAGE=hello world", printenv, MESSAGE]. The app sets MESSAGE and invokes printenv. The tooltip shows the shell spelling 'MESSAGE=hello world' printenv MESSAGE, which invokes a command named MESSAGE=hello world when typed in a shell. The assignment spelling is MESSAGE='hello world' printenv MESSAGE.
- evidence: read
- severity: low
- fix:
- size: function
- cause: environment prefixes and command arguments share the same quoting rule
- confidence: sure

## Templated artwork previews accept filenames the app refuses
- where: internal/site/figure/figure.go:220 (nodeHTML)
- scenario: A recipe ships release candidate.png and a templated asset resolves to "release candidate". Site artOf indexes the file and the figure draws it. MenuIcon.asset rejects the space in the resolved name, so the app draws no icon. The preview should apply the same name constraint before looking up the published image.
- evidence: read
- severity: low
- fix:
- size: line
- cause: file existence is checked without the runtime's asset-name constraint
- confidence: sure

## A YAML document marker with a comment is colored as scalar text
- where: internal/site/figure/highlight.go:168 (line)
- scenario: A YAML fence starts with "--- # menu configuration" or uses "... # end" between documents. The parser recognizes the marker and comment. The highlighter only recognizes an exact bare marker and colors the marker as plain text. With an inline root mapping such as "--- {app: {name: worker}}", the missed marker also lets plainEnd consume the opening brace and first key together.
- evidence: read
- severity: low
- fix:
- size: function
- cause: whole-line comparison for document indicators
- confidence: sure

## A plain label reading separator is highlighted as a menu directive
- where: internal/site/figure/highlight.go:74 (class)
- scenario: A menu contains both "- separator" and "- text: separator". The former draws a divider. The latter draws the literal label separator, just like any other plain text label, but both words take the special literal color because classification ignores their YAML positions.
- evidence: read
- severity: low
- fix:
- size: function
- cause: the separator directive is recognized by text alone
- confidence: sure

## A dark artwork variant can change the width of a preview row
- where: internal/site/figure/figure.go:113 (iconHTML)
- scenario: A recipe supplies a 32-by-32 light PNG and a 64-by-32 dark version of the same asset. The Swift asset renderer sizes the image from the light PNG and fits the dark PNG inside that fixed rectangle. The figure selects the dark PNG directly, and site.css sets a fixed height and automatic width, so the dark icon occupies twice the width and moves the adjacent text.
- evidence: read
- severity: low
- fix: internal/site/build.go, internal/site/assets/site.css
- size: design
- cause: the HTML image has no sizing constraint derived from its light asset
- confidence: sure

## Files read

internal/site/figure/figure.go
internal/site/figure/highlight.go
internal/site/figure/symbols.go
internal/site/figure/tint.go

<!-- done: 6 findings, files read: 4 -->

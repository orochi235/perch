## Blank menu expressions silently fall back to ordinary rows
- where: internal/backend/swiftappkit/render/menu.go:86 (menuGen.item)
- scenario: Give a static menu row `each: ""` while editing its list expression. The menu parser stores the empty string, and the renderer emits one ordinary row instead of reporting that the written expression names no list. The same omission test silently drops `separator: ""` in this function and `enabled: ""` or `header: ""` in itemLook. A written condition or list expression should be checked, as an empty `when:` already is.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go, internal/spec/menu/look.go
- size: function
- cause: omitted keys and blank expressions share the same zero value
- confidence: sure

## A Swift hook can be shadowed by an emitted local
- where: internal/backend/swiftappkit/render/menu.go:269 (menuGen.action)
- scenario: Define the valid Swift type `results` with a static method `refresh()` in Sources and point an ordinary item at `swift: results.refresh`. The parser accepts the reference, but renderMenu's `results: Results` parameter takes precedence in the emitted reference. Swift tries to look up an instance member on the poll result and the app fails to compile even though the documented static hook exists. The same name is captured by renderQuit for a quit button.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/quit.go
- size: function
- cause: unqualified hook type references share scope with generated locals
- confidence: sure

## A POST action can advertise JSON while sending an empty body
- where: internal/backend/swiftappkit/render/menu.go:279 (menuGen.action)
- scenario: Write `post: {url: "https://example.com/reload"}` and omit the documented JSON body. The spec accepts the URL and node.JSON gives the absent body an empty string. LowerJSON emits a Swift empty string, and Act.post sends zero bytes with Content-Type application/json. An endpoint that parses its JSON body rejects the request. The build should require the body or emit a documented valid JSON default.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: line
- cause: missing body bypasses JSON serialization and validation
- confidence: sure

## Quit prompt text leaves CEL holes visible
- where: internal/backend/swiftappkit/render/quit.go:33 (emitQuit)
- scenario: Set `confirm: "Quit while {{jobs.data.count}} jobs are running?"` with a declared count, or put the hole in a button's text. The alert displays the braces and expression verbatim. The expressions reference says every hole is CEL, and the same quit rule already evaluates its condition and action arguments against the poll. A misspelled count in this prompt also passes build without an expression error.
- evidence: read
- severity: low
- fix:
- size: function
- cause: prompt strings use Swift literal escaping instead of template lowering
- confidence: sure

## Files read

internal/backend/swiftappkit/render/badge.go
internal/backend/swiftappkit/render/face.go
internal/backend/swiftappkit/render/look.go
internal/backend/swiftappkit/render/menu.go
internal/backend/swiftappkit/render/quit.go
internal/backend/swiftappkit/render/render.go
internal/backend/swiftappkit/render/results.go
internal/backend/swiftappkit/render/states.go
<!-- done: 4 findings, files read: 8 -->

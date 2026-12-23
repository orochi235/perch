## Failed watches expose JSON from their failed responses
- where: internal/backend/swiftappkit/render/results.go:124 (emitDecode)
- scenario: A JSON run watch prints a cached jobs list and exits 1, or a JSON HTTP watch returns a JSON response with status 503. The result sets ok false but still decodes the body, so an each over those jobs can render failed-response data. The schema says a failed watch leaves data null, which means leaving the declared shape at its zero value when typed.
- evidence: read
- severity: medium
- fix: —
- size: line
- cause: decoding ignores outcome success
- confidence: sure

## Reading a fallback state recomputes earlier states exponentially
- where: internal/backend/swiftappkit/render/states.go:49 (emitStateList)
- scenario: A widget with 25 ordered guarded states for different service or deployment phases and a fallback reads that fallback in status and menu. When all guards are false, each computed property evaluates every earlier computed property again. One fallback read performs over 16 million evaluations of the first guard alone, delaying redraw on the main thread. Evaluating the ordered guards once would take linear time.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: recursively recomputed state prefixes
- confidence: sure

## A field's indent is accepted and then discarded
- where: internal/backend/swiftappkit/render/menu.go:146 (menuGen.body)
- scenario: Adding indent: 2 to a search field passes parseLook and checkField, but the field path bypasses itemLook and the emitted field has no indent. Even indent: misspelledWatch.size passes the build because that expression is never lowered. The field should either honor indent or reject it at build time like the other unsupported presentation keys.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: line
- cause: field validation omits indent
- confidence: sure

## Literal badge lists reject documented placement interpolation
- where: internal/backend/swiftappkit/render/badge.go:29 (itemBadges)
- scenario: An each row uses a literal badge list with text: New and at: "{{it.position}}", where position is a declared string that holds start or end. The schema says list fields take holes, but parseBadge rejects the placement and the emitter only supports a static Swift string there. The row should place the badge according to its element.
- evidence: read
- severity: low
- fix: internal/spec/look/badge.go
- size: function
- cause: badge placement is treated as a static enum
- confidence: sure

## Quit buttons silently discard unsupported menu-item keys
- where: internal/backend/swiftappkit/render/quit.go:49 (emitQuit)
- scenario: A button on a stop-and-quit prompt says text: Stop Server, agent: svc.stop, enabled: svc.loaded. parseQuitButton accepts enabled because it decodes the full menu item mapping, but only passes the text and action through. The generated prompt offers the button even when svc.loaded is false. The schema permits only text and an action on a button, so the build should flag enabled and direct the author to the rule's when.
- evidence: read
- severity: medium
- fix: internal/spec/menu/quit.go
- size: function
- cause: quit buttons decode menu fields they cannot represent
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

<!-- done: 5 findings, files read: 8 -->

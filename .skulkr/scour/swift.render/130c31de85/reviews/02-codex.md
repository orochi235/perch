## Failed watches expose decoded success data
- where: internal/backend/swiftappkit/render/results.go:124 (emitDecode)
- scenario: A JSON run watch exits 1 after printing a valid partial result such as {"jobs":["stale"]}, or a JSON HTTP watch returns 503 with that body. The initializer sets ok false but still decodes the payload, so a menu iterating jobs displays a stale row. The documented failure behavior leaves data at its null or shaped default.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/results.go
- size: line
- cause: JSON decoding is unconditional on watch success
- confidence: sure

## Reading a fallback state can stall status and menu rendering
- where: internal/backend/swiftappkit/render/states.go:50 (emitStateList)
- scenario: A dashboard declares 26 ordered states for the string statuses its CLI reports, including the final fallback. When none of the first 25 matches, reading the fallback recursively rechecks all preceding computed properties, requiring over 33 million state evaluations instead of one pass. Opening the menu or updating the status item with this state can stall.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/states.go
- size: function
- cause: computed properties recursively reevaluate overlapping prefixes
- confidence: sure

## Search fields silently discard indent expressions
- where: internal/backend/swiftappkit/render/menu.go:147 (body)
- scenario: A search field with indent: 2 displays at the default indent. Worse, indent: missing.level on the same field passes build because the parser accepts indent and the field branch returns before itemLook can lower it. The setting should either work or be rejected at build time, as other unsupported field styling is.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: line
- cause: the field variant bypasses look lowering while its parser accepts indent
- confidence: sure

## Inline badge placement cannot use the documented interpolation
- where: internal/backend/swiftappkit/render/badge.go:29 (itemBadges)
- scenario: An each row sets a badge's at to "{{it.urgent ? 'start' : 'end'}}" to put urgent badges before their label. The schema promises holes in inline badge fields. The parser rejects the value, and the inline renderer emits at as a literal, although expression-backed badges can already pass a computed at to the same Swift initializer.
- evidence: read
- severity: low
- fix: internal/spec/look/badge.go
- size: function
- cause: inline placement is modeled and emitted as a literal enum
- confidence: sure

## Computed positive font sizes can render below the supported minimum
- where: internal/backend/swiftappkit/render/look.go:35 (itemLook)
- scenario: An each feed supplies integer font sizes and one row's size is 4. The equivalent literal size is rejected for being below 6, but size: it.fontSize forwards 4 to Look.font, which caps only the upper end and draws the row at 4 points. Positive result sizes should stay in the documented 6–32 point range.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/menu/Look.swift
- size: line
- cause: dynamic font sizes have an upper bound only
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

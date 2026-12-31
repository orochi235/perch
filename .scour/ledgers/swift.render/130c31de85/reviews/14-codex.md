## A declared boolean badge label builds and displays as text
- where: internal/backend/swiftappkit/render/badge.go:56 (badgesFromExpr)
- scenario: Declare a JSON watch shape with `badges: [{text: bool}]` and use that list as a menu item's `badges:` expression. When the command prints `{"badges":[{"text":false}]}`, the menu draws a pill labeled “false”. The badge schema allows a declared text label to be a string or number, so the boolean declaration should fail at build time.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: Badge text bypasses declared field type checks and uses generic text coercion.
- confidence: sure

## An untyped badge treats the JSON string "false" as plain
- where: internal/backend/swiftappkit/render/badge.go:74 (badgesFromExpr)
- scenario: An unshaped JSON watch supplies `{"badges":[{"text":"Serving","plain":"false","bg":"green"}]}` to `badges: w.data.badges`. The generated accessor uses CEL condition truthiness, so the nonempty string turns the pill into plain text and drops the green background. The data-driven form uses the same boolean `plain` field as the inline form. A string value should leave the default pill in place.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: The emitter uses general CEL truthiness to read a boolean option from a JSON record.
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

<!-- done: 2 findings, files read: 8 -->

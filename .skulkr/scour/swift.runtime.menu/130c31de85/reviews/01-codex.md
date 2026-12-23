## An untyped indent can crash the app when the menu opens
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:58 (Draw.look)
- scenario: Use `indent: rows.data.depth` with an unshaped JSON watch that reports `{"depth":"NaN"}` for an unavailable numeric value. LowerNumber emits `.asDouble`, which parses the string as NaN. The clamp keeps its first operand when comparisons with NaN fail, and `Int(NaN)` traps while building the menu. An unavailable indent should fall back to zero.
- evidence: read
- severity: medium
- fix: 
- size: line
- cause: unchecked non-finite indent before integer conversion
- confidence: sure

## Expression-driven font sizes can render below the documented minimum
- where: internal/backend/swiftappkit/runtime/menu/Look.swift:27 (Look.font)
- scenario: Set `size: "ready ? 13 : 1"` with a declared boolean state named ready. Numeric literals written directly in YAML are range-checked, but the expression lowers to a Double and on the false branch the runtime requests a one-point menu font. A positive size should stay within the documented 6–32 point range.
- evidence: read
- severity: medium
- fix: 
- size: line
- cause: runtime size only clamps the upper bound
- confidence: sure

## A field silently discards indent expressions, including invalid ones
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:122 (Draw.menu)
- scenario: Add `indent: missing.depth` to the documented Search GitHub field. The parser's field check omits indent and the emitter returns from its field branch before lowering the look, so the undefined name passes the build and the field renders at its fixed inset. A valid `indent: 2` is silently ignored on the same path. The build should reject unsupported field indentation or validate and apply it.
- evidence: read
- severity: medium
- fix: internal/spec/menu/menu.go
- size: line
- cause: field validation omits an option its runtime representation cannot carry
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 3 findings, files read: 4 -->

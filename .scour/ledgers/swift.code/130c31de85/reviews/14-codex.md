## A hand-written CodingKey action type prevents shaped watches from compiling
- where: internal/backend/swiftappkit/swift/shapes.go:280 (emitObjects)
- scenario: Add `enum CodingKey { static func show() {} }` in Sources and call it with `swift: CodingKey.show`. Add a JSON watch with `shape: {name: string}`. The generated nested enum inherits from the app's concrete CodingKey instead of Swift's protocol, so it cannot be used in `decoder.container(keyedBy:)`. An empty object shape hits the same collision at line 267. The action type is allowed and the generated shape should use the standard protocol.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: unqualified standard-library protocol
- confidence: sure

## A hand-written Swift action type can hide the standard-library module in decoder signatures
- where: internal/backend/swiftappkit/swift/shapes.go:290 (emitObjects)
- scenario: Declare `enum Swift { static func show() {} }` in Sources and wire `swift: Swift.show` into an app with a shaped JSON watch. Swift can bind `Swift.Decoder` to the app's type, which has no nested Decoder, instead of the module. Both generated shape initializers and the runtime JSONValue initializer use that spelling, so the action's otherwise valid name can prevent compilation.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: module qualification can resolve to a same-named type
- confidence: likely

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 2 findings, files read: 3 -->

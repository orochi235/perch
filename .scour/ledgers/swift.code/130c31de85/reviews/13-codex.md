## A Swift action type named CodingKey breaks shaped watches
- where: internal/backend/swiftappkit/swift/shapes.go:280 (emitObjects)
- scenario: Define `enum CodingKey { static func show() {} }` in Sources, add a menu action `swift: CodingKey.show`, and declare a JSON watch with `shape: {name: string}`. The private key enum is emitted with the unqualified conformance `String, CodingKey`. The app's own enum shadows the standard protocol, so Swift cannot compile the key enum or use it with the keyed decoder. The same collision exists in the empty-object branch at line 267. The watch should decode regardless of the action type's name.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: unqualified standard protocol in generated key enums
- confidence: sure

## A Swift action type named Swift can hide the module used by generated decoders
- where: internal/backend/swiftappkit/swift/shapes.go:290 (emitObjects)
- scenario: Define `enum Swift { static func show() {} }` in Sources and use `swift: Swift.show` alongside a JSON watch with `shape: {name: string}`. The handwritten type and generated files share a module. The generated `Swift.Decoder` can then resolve through the handwritten type, which has no nested Decoder, and fail compilation. Both shaped-object initializers and the runtime JSONValue initializer use that spelling. The action name should not affect decoding.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: design
- cause: module qualifier can be shadowed by a handwritten type
- confidence: likely

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 2 findings, files read: 3 -->

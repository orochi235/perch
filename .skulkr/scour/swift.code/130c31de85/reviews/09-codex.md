## A Swift action type named Decoder breaks every generated shape
- where: internal/backend/swiftappkit/swift/shapes.go:284 (emitObjects)
- scenario: An app with a shaped watch adds `swift: Decoder.show` and defines `enum Decoder { static func show() {} }` in its Sources. Both generated object initializer paths spell the argument type `Decoder` unqualified, so it resolves to the app's action type. The initializer can no longer satisfy Decodable or call `container(keyedBy:)`. The app should compile with the generated initializer accepting Swift.Decoder.
- evidence: read
- severity: low
- fix:
- size: line
- cause: unqualified standard-library decoder type
- confidence: sure

## A watch can generate a shape that shadows an imported Swift type used by an action
- where: internal/backend/swiftappkit/swift/shapes.go:51 (NameStructs)
- scenario: A watch named `dispatch` declares an object shape. An action `Exporter.show` uses `DispatchData.empty` in Sources after importing Dispatch. The generated `DispatchData` struct takes precedence over the imported type in the app module, so the action stops compiling even though its named type, Exporter, does not conflict. Generated shape names should leave access to imported types intact.
- evidence: read
- severity: low
- fix:
- size: design
- cause: generated types occupy the same unqualified namespace as imports
- confidence: sure

## Files read

internal/backend/swiftappkit/swift/code.go
internal/backend/swiftappkit/swift/literal.go
internal/backend/swiftappkit/swift/shapes.go

<!-- done: 2 findings, files read: 3 -->

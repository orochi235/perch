## Clearing a PerchKit tint can leave an open dropdown tinted
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:526 (MenuGlass.follow)
- scenario: On macOS 26, open a PerchKit status menu with a dark opaque tint and use a main-run-loop timer during tracking to call the documented `perchTint(color: nil)`. The button is restored immediately, but its already-tinted dropdown retains the glass tint and forced text appearance until a popup window update, another menu opening, or item teardown. Changing the tint through `perchTint` has the same delay. Generated apps also rely on popup window updates when polling changes the tint.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/StatusItem.swift, internal/backend/swiftappkit/main.go
- size: design
- cause: tint refresh is driven only by popup window notifications
- confidence: sure

## A tinted menu can recolor another menu that is still fading out
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:527 (MenuGlass.follow)
- scenario: In a PerchKit app with two status items, dismiss the first item's dropdown and immediately open the second item's red-tinted dropdown while the first popup is still fading. If AppKit updates the first popup before it disappears, the second observer accepts it as one of its own windows and applies red glass and the corresponding text appearance to it. The fade should use the first menu's appearance. The runtime explicitly keeps fading popup windows around for restoration, but the update guard checks only the window class and whether the second menu is tracking.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: design
- cause: popup updates have no menu ownership check
- confidence: likely

## Clearing a tint can overwrite a layout change made by the app
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:90 (TintPainter.position)
- scenario: A hand-written status item starts with `button.imagePosition = .imageLeft` and applies a chip with `wrap: .all`. The app later sets `button.imagePosition = .imageOverlaps` for a layout that puts its title over the image and calls `perchTint(color: nil)`. Clearing the tint puts back the old `.imageLeft` instead of keeping the app's newly chosen layout. The comparator treats an explicit overlap as equivalent to PerchKit's covered position.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/StatusItem.swift
- size: function
- cause: layout comparison conflates explicit overlap with AppKit's implicit overlap
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 3 findings, files read: 2 -->

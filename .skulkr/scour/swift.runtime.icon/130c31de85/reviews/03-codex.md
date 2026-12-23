## Removing a tinted status item leaves permanent notification observers
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:305 (StatusButton.follow), internal/backend/swiftappkit/runtime/icon/Icon.swift:329 (MenuGlass.follow)
- scenario: A PerchKit app creates and removes a status item as an account connects and disconnects → each new item leaves two menu tracking observers, a workspace activation observer, and, on macOS 26 with the matching SDK, a window update observer. Each subsequent notification still dispatches to the accumulated callbacks after the items are gone.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/StatusItem.swift, internal/backend/swiftappkit/main.go
- size: design
- cause: block observer tokens are discarded instead of being owned and removed
- confidence: sure

## Each PerchKit item can recolor the other items' menus
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:332 (MenuGlass.follow)
- scenario: A macOS 26 PerchKit app sets red menu tint on one status item and calls perchTint with a normal dot on another → opening the red item's dropdown invokes both callbacks on the same window. The dot item's callback can clear both tint and appearance, and can continue doing so after that item is removed. Generated window apps can likewise apply a status tint to unrelated popup menus that use the same window class.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/StatusItem.swift, internal/backend/swiftappkit/main.go
- size: design
- cause: the window observer matches a class without identifying the owning menu
- confidence: sure

## A fully transparent dot still cuts a hole in the icon
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:237 (Tint.dot)
- scenario: Set a valid dot tint with opacity 0, or let a CEL opacity expression reach zero while the widget is idle → the tinted dot disappears but the clear ellipse still erases an area of the glyph or artwork under the corner. The zero-opacity tint should leave the icon intact.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: the cutout ignores tint opacity
- confidence: sure

## A chip set to wrap the badge drops the badge when there is no image
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:294 (StatusButton.paint)
- scenario: Set a PerchKit item's title to a count and use a chip with wrap .all before its optional image is available, or run a generated count widget using an SF Symbol unavailable on that macOS version → no chip is drawn and the button title is cleared. The documented missing-symbol behavior can leave the icon absent while the badge remains visible.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: title suppression depends on the requested wrap instead of whether the badge was drawn
- confidence: sure

## An untinted status asset is sized differently from the schema's documented 18 points
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:23 (MenuIcon.image)
- scenario: Ship 36-pixel-tall artwork following the schema's 2× guidance → on a 24-point menu bar the runtime sizes it to 19 points, and on a 22-point bar to 17 points, although the schema promises scaling to 18 points.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: the artwork height follows bar thickness while the schema specifies a fixed height
- confidence: sure

## Dark artwork is selected using the app appearance instead of the drawing surface
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:98 (MenuIcon.load)
- scenario: Provide a dark alternate for a menu item asset and open its dropdown with a strong dark menu tint in an otherwise light app → MenuGlass sets darkAqua on the popup window, but asset lookup checks NSApp and loads the light-surface artwork. The same lookup cannot distinguish a status button whose effective appearance differs from the app's.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: asset selection is tied to the global appearance and happens before the popup appearance is applied
- confidence: sure

## Automatic ink can pick the lower-contrast color for green backgrounds
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:164 (Tint.ink)
- scenario: Set a colored menu icon's bg to #00aa00 without fg, or use that color for a solid chip → the routine chooses white at about 3.1:1 contrast. Black gives about 6.7:1. The same helper chooses the text appearance for strongly tinted menus.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: a weighted sum of gamma-encoded channels and a fixed threshold replace a relative-luminance contrast comparison
- confidence: sure

## PerchKit adds spacing to an existing title and keeps it after tint is cleared
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:72 (TintPainter.paint)
- scenario: A hand-written item sets its title to "Ready", calls perchTint without a badge, then calls perchTint(color: nil) → the original title becomes " Ready" on both calls because its content is routed through generated badge formatting. An app-provided title with intentional leading or trailing spaces also loses its original spacing.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: function
- cause: the original button title is stored as a normalized badge rather than preserved as a title
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 8 findings, files read: 2 -->

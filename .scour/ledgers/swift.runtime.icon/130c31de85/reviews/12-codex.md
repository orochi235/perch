## Clearing a wrapped chip can overwrite the app's new overlap layout
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:90 (TintPainter.position)
- scenario: A caller applies a chip with `wrap: .all` to a button using `.imageLeading`, then explicitly changes the button to `.imageOverlaps` and clears the tint. The comparison treats any current `.imageOverlaps` as PerchKit's write and restores `.imageLeading`. The caller's new layout should survive clearing the tint.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: ownership check treats an explicit overlap layout as a library write
- confidence: sure

## Clearing a badge can restore an obsolete title after the app updates it
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:53 (Covered.own)
- scenario: An app starts with title `"Idle"` and temporarily shows badge `"12"` beside the icon. When the count becomes the app's actual title, the app sets `button.title = " 12"` and calls `perchTint(color: nil)`. The written title equals the badge's stored attributed title, so clearing restores `"Idle"` instead of leaving the new title in place. The documented update sequence permits setting the title before calling PerchKit again.
- evidence: read
- severity: low
- fix: —
- size: design
- cause: value equality cannot distinguish a caller's write from the badge overlay
- confidence: sure

## A nested popup can acquire the status menu's tint
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:526 (MenuGlass.follow)
- scenario: On macOS 26, a hand-written app uses PerchKit's `menu: true` on a status menu with a custom item view that opens its own contextual menu. While the outer menu is still tracking, an update from the nested popup passes the outer menu's open flag and popup window class check. The nested context menu receives the status menu's glass and text appearance even though it is outside that menu's submenu tree.
- evidence: read
- severity: medium
- fix: —
- size: design
- cause: popup ownership inferred solely from the outer menu's tracking flag
- confidence: likely

## An open menu does not apply a new PerchKit tint until another window update
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:25 (NSStatusItem.perchTint)
- scenario: A hand-written app has a menu open with red tinted glass and a timer calls `perchTint(color: nil)` or changes the color to blue while the menu sits idle. The call redraws the status button only. The glass and forced appearance remain red until a popup update happens or tracking closes and another menu begins. The open menu should reflect the new tint when the caller changes or clears it.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: function
- cause: explicit tint changes repaint only the button
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 4 findings, files read: 2 -->

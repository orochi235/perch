## A wrapped chip badge disappears from the status item's accessible text
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:345 (StatusButton.paint)
- scenario: A generated inbox app uses the documented chip with `wrap: all` and reports four unread messages. The count exists only as pixels inside a newly drawn NSImage with no accessibility description, and the button title is cleared. A screen reader has no count to announce, although the same badge outside the chip is button text.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: rasterizing the badge drops its text semantics
- confidence: sure

## Menu tint can recolor a popup that belongs to another control
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:389 (MenuGlass.follow)
- scenario: A PerchKit app puts an NSPopUpButton in a custom status menu item view. Opening the control's own popup while the status menu tracks leaves the outer menu marked open. Any update from the control's NS​​PopupMenuWindow with a glass view receives the status menu's tint and forced appearance, even though the popup is neither the status menu nor its submenu.
- evidence: read
- severity: low
- fix: —
- size: design
- cause: popup window class and a global tracking flag substitute for menu ownership
- confidence: likely

## Replacing a menu while it tracks can leave the chip clear
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:366 (StatusButton.track)
- scenario: A PerchKit app replaces its status menu from the old menu's action or close handling before the old menu posts didEndTracking. Begin matched the old menu, but end compares against the replacement and is ignored. The chip stays clear during subsequent redraws until a complete tracking cycle for the new menu.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: end notification is matched against the current menu rather than the menu that began tracking
- confidence: sure

## Clearing PerchKit tint leaves the app's button opacity overridden
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:87 (TintPainter.paint)
- scenario: A handwritten app uses `button.alphaValue = 0.4` for its own disabled or paused state, applies a tint, then calls `perchTint(color: nil)`. Both calls go through StatusButton.paint, which assigns 1 on the active display instead of composing with or restoring the app's 0.4. Subsequent menu and activation notifications still repaint and overwrite any opacity the app sets after clearing.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: design
- cause: painter owns the button's opacity without tracking the underlying value or releasing it
- confidence: sure

## A PerchKit dot rewrites the title even when no badge is supplied
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:78 (TintPainter.paint)
- scenario: A handwritten app sets `button.title = "  Ready "` and calls `perchTint(color: "teal")`. The existing title is trimmed and replaced with `" Ready"` although the dot only needs to change the image and the caller supplied no replacement badge. The same path affects a chip with `wrap: .icon`, whose title stays outside the chip.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: the existing title is treated as generated badge text even when drawn outside the icon
- confidence: sure

## A colored symbol chooses contrast before it knows the menu appearance
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:55 (MenuIcon.colored)
- scenario: A light app opens a strongly tinted dark menu containing a symbol with only a dynamic system background such as `red`. The runtime picks a fixed black or white glyph from the background as resolved when the menu image is constructed. The background is then resolved again in the image drawing callback under the menu's appearance. A background whose light and dark variants fall on opposite sides of the contrast threshold gets the wrong ink.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: contrast calculation and dynamic background drawing use different appearance contexts
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift
<!-- done: 6 findings, files read: 2 -->

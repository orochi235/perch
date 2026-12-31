## Clearing a PerchKit tint can leave its open menu tinted
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:124 (TintPainter.paint)
- scenario: A hand-written app opens a menu with a strong `menu: true` tint, then calls `perchTint(color: nil)` from a timer while the menu is still tracking. The button is restored immediately, but the glass and its forced appearance stay tinted until a popup window happens to post another update or another menu begins tracking. The clear call should also restore the open dropdown.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: design
- cause: clearing the button does not invalidate the glass painter
- confidence: sure

## Setting a new button title equal to the displayed badge loses the new title
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:53 (Covered.own), internal/backend/swiftappkit/runtime/icon/StatusItem.swift:67 (Covered.clear)
- scenario: An app starts with title `Idle`, calls `perchTint(color: "teal", badge: "12")`, then sets the button's title to ` 12` and calls `perchTint(color: nil)` as documented after changing the button. The title equals the painter's last attributed title, so clearing restores `Idle` over the app's new title. The button should keep the new title.
- evidence: read
- severity: low
- size: design
- cause: property equality is used to identify who last wrote the title
- confidence: sure

## An explicitly selected overlapping image position is overwritten on clear
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:90 (TintPainter.position)
- scenario: An app begins with an image and a title beside it, applies a chip with `wrap: .all`, then sets its button's image position to `.imageOverlaps` for its own layout and calls `perchTint(color: nil)`. The comparison treats every held `.imageOverlaps` as the tint's write, so clearing reverts to the old side-by-side layout even when the painter recorded `.imageOnly`.
- evidence: read
- severity: low
- size: design
- cause: overlap is unconditionally treated as a painter-owned value
- confidence: sure

## Other popup menus can inherit the status menu's tint
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:526 (MenuGlass.follow)
- scenario: A PerchKit status menu has a custom item view with an editable text field. While that menu is still tracking, the user opens the field's own contextual menu. If AppKit draws it in an `NSPopupMenuWindow` with a glass view, the observer applies the status menu's tint and can force its text appearance too. The contextual menu is a separate menu tree. The handler never checks whether the popup belongs to the status menu or one of its submenus.
- evidence: read
- severity: low
- size: design
- cause: popup ownership inferred from the tracking flag alone
- confidence: likely

## A reused popup window can keep drawing tint into its old glass view
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:530 (MenuGlass.follow)
- scenario: While a tinted menu is tracking, AppKit rebuilds a popup's content and swaps out its glass view while retaining the window. The update handler finds the replacement glass, then looks up the old record using only the window and draws through its weak reference to the previous glass. The visible patch stays untinted even though the window can still have the forced text appearance.
- evidence: read
- severity: low
- size: function
- cause: cached glass identity is not checked on window update
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 5 findings, files read: 2 -->

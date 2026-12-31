## Clearing PerchKit tint leaves the open dropdown tinted until another window update
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:25 (NSStatusItem.perchTint)
- scenario: On macOS 26, apply a dark opaque chip with `menu: true`, open the menu, then call `perchTint(color: nil)` from a main-thread timer during tracking → the button is restored immediately, but the popup keeps the old glass color and forced appearance until AppKit next posts an update for a recognized popup window or another menu opens. Clearing the tint should restore the already-open menu too. The same gap affects changing the menu color.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: design
- cause: popup updates depend on AppKit window notifications
- confidence: sure

## The status menu tint also reaches unrelated popup windows
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:527 (MenuGlass.follow)
- scenario: A PerchKit app shows an independent contextual or popup menu during its tinted status menu's tracking loop, for example from a custom menu item view → any `NSPopupMenuWindow` updated while the status menu is still tracking receives its tint and forced appearance. Only the status menu and its submenus should inherit those settings.
- evidence: read
- severity: low
- size: design
- cause: tracking state substitutes for popup ownership
- confidence: likely

## PerchKit mistakes an app-set overlapping layout for its own hidden-title layout
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:90 (TintPainter.position)
- scenario: Set a status button to `.imageLeft`, apply a wrapped chip to hide its title, then explicitly change the button's layout to `.imageOverlaps` before clearing the tint → `Covered.clear` restores the old `.imageLeft` because the comparison treats every held `.imageOverlaps` as the library's value. The layout the app assigned should survive clearing.
- evidence: read
- severity: low
- size: function
- cause: unconditional overlap equivalence
- confidence: sure

## Status badges discard whitespace beyond the line break itself
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:452 (StatusButton.oneLine)
- scenario: A generated rule uses `badge: message.out` and the watch prints `A\n\nB` with a blank line in the middle → the badge displays `A B`. The schema says each line break becomes a space, which gives `A  B`. Indentation and intentional spaces on either side of the breaks are also stripped.
- evidence: read
- severity: low
- size: function
- cause: splitting and trimming instead of replacing line breaks
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 4 findings, files read: 2 -->

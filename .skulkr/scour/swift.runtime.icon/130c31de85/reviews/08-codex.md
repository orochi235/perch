## PerchKit dots and chips lose the foreground of custom template icons
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:229 (Tint.apply)
- scenario: Set the button image to a custom black template mask and call the documented PerchKit tint API with a teal dot or chip. The non-symbol image cannot take the symbol configuration, so the drawing handler paints the original mask's pixels into a non-template image. On a dark bar the icon can disappear into the background, and on an opaque dark chip it misses the white foreground selected for the badge.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: the fallback draws template source pixels without applying the chosen foreground
- confidence: sure

## A wrapped badge can exceed the chip's drawing height
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:290 (Tint.chip)
- scenario: A PerchKit caller uses a small custom status image such as an 8-point indicator and passes badge: "12" with wrap: .all. The chip is only 12 points high even when the measured menu-bar-font label is taller. The drawing code centers the label partly outside the image, allowing the count to be clipped. The patch and canvas should accommodate the badge as well as the icon.
- evidence: read
- severity: low
- fix:
- size: function
- cause: chip height ignores measured badge height
- confidence: likely

## Replacing an open PerchKit menu can leave the chip permanently clear
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:367 (StatusButton.track)
- scenario: A hand-written app swaps its status item's menu during tracking, for example from an action that installs the menu for the new mode. If the old menu ends tracking after the assignment, its end notification is discarded because it no longer matches the current menu. The next activation redraw still uses menuOpen: true and leaves the chip clear while both menus are closed. MenuGlass uses the same tracker and can also keep treating later popup updates as belonging to the old session.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: the end notification is matched against the current menu instead of the one that began tracking
- confidence: likely

## Menu glass tint can remain on a popup after tracking ends
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:389 (MenuGlass.follow)
- scenario: Open a strongly tinted status menu, then close it and let AppKit reuse its popup window for the window app's mirrored Status menu or a context menu. The observer writes tintColor and window.appearance onto the popup but never restores either at the end of tracking. When an untracked menu uses that popup, the observer ignores its updates and the old tint and forced appearance can carry over.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: popup appearance mutations have no restoration path
- confidence: likely

## A wrapped implicit badge cannot be cleared by updating the button title
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:76 (TintPainter.paint)
- scenario: Set a button's title to "12", apply a chip with wrap: .all and omit badge. When the count reaches zero, set the title to "" and reapply the tint as documented for changes to the button. The previous paint already blanked the title, so the equality check leaves the stored title at "12" and draws it again. The explicit badge: "" route works, but the documented title-driven route cannot express this update.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: caller title updates are inferred from equality with the renderer's output
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 5 findings, files read: 2 -->

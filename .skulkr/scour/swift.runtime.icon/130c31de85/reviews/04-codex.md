## A tinted menu window can carry its tint into a different menu
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:389 (MenuGlass.follow)
- scenario: In a PerchKit app, tint one status item's menu and leave a second status item entirely unmanaged. Close the tinted menu and open the other one. If AppKit reuses the popup window, its glass color and forced appearance can carry over because the observer stops writing as soon as the first menu closes. The other menu should use its normal glass and appearance.
- evidence: read
- severity: medium
- size: design
- cause: popup window properties are mutated without restoring them at the end of tracking
- confidence: likely

## A high-opacity chip does not choose dark artwork for its own background
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:284 (Tint.chip)
- scenario: On a light menu bar, use an asset with dark strokes in its base PNG and light strokes in its dark PNG. Set a black chip with opacity 1. The chip draws the base PNG against black because the asset callback at line 108 sees the bar's light appearance. The artwork should use its dark variant on the black patch and switch back to the bar's appearance when the patch clears.
- evidence: read
- severity: medium
- size: function
- cause: chip drawing inherits the surrounding appearance when it draws the asset over its own opaque patch
- confidence: sure

## Moving focus between displays inside one app leaves a colored status item faded incorrectly
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:354 (StatusButton.follow)
- scenario: With separate menu bars on two displays, switch between two windows of the same foreground app on different displays. The active menu bar moves while the frontmost application stays the same, so the workspace activation observer does not recompute the colored item's alpha. A PerchKit status item can keep its old fade until a different app activates or its menu opens or closes.
- evidence: read
- severity: medium
- size: function
- cause: redraw observes app activation but alpha depends on the active screen
- confidence: likely

## Replacing the menu while it tracks can leave the chip permanently clear
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:363 (StatusButton.track)
- scenario: A hand-written app replaces its status item's menu from a command in the current menu. If the old menu ends tracking after the replacement, its end notification fails the identity check against the new menu. The next redraw still treats the menu as open and the chip stays clear until a matching tracking cycle completes.
- evidence: read
- severity: low
- size: function
- cause: end tracking compares against the current menu instead of the menu whose begin was accepted
- confidence: likely

## A title explicitly cleared under a wrapped chip comes back when tint is cleared
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:76 (TintPainter.paint)
- scenario: Set the title to "Ready", then apply a chip with wrap .all and no explicit badge. PerchKit blanks the button title and draws "Ready" in the chip. Now set the title to "" and call perchTint again as documented. The chip still shows "Ready", and clearing the tint puts "Ready" back on the button. An explicit empty badge serves the badge use case, but the documented title update path cannot clear the saved title.
- evidence: read
- severity: medium
- size: design
- cause: comparing the current title string with the last rendered string cannot detect a write of the same value
- confidence: sure

## First applying a chip during menu tracking draws its patch over the open-menu highlight
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:78 (TintPainter.paint)
- scenario: A PerchKit app first calls perchTint with a chip while its menu is already tracking, for example from a main-thread update delivered in the tracking loop. Both observers are registered after the begin notification and the painter starts with menuOpen false. The patch stays colored over the open item and any requested menu tint misses the current opening.
- evidence: read
- severity: low
- size: design
- cause: initial tracking state is derived solely from future begin and end notifications
- confidence: sure

## Clearing tint does not restore a button's attributed title
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:74 (TintPainter.paint)
- scenario: Set the AppKit button's attributedTitle to an attributed "Ready" with a custom font or color, apply a chip with wrap .all, then call perchTint(color: nil). The plain title string comes back without the attributes originally supplied by the caller.
- evidence: read
- severity: low
- size: function
- cause: the painter captures and restores only the plain title string
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 7 findings, files read: 2 -->

## Each discarded PerchKit status item leaves notification observers behind
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:75 (TintPainter.paint)
- scenario: A hand-written app removes and recreates a tinted status item as a feature is disabled and enabled → every discarded item leaves three block observers registered, plus a glass observer on macOS 26 with the corresponding SDK. Weak captures release the item but never unregister the callbacks, so memory and notification work grow with each cycle.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: design
- cause: observer tokens discarded
- confidence: sure

## PerchKit tint painters overwrite each other's menu colors
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:329 (MenuGlass.follow)
- scenario: A hand-written app gives one status item a red menu tint and calls perchTint on a second with the default menu: false → both painters process every popup update, and the second can clear the first item's glass tint and appearance. Two differently tinted items can likewise overwrite one another instead of each tinting its own menu and submenus.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/StatusItem.swift, internal/backend/swiftappkit/main.go
- size: design
- cause: popup updates have no menu ownership check
- confidence: sure

## Zero-opacity dots still punch a hole in the icon
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:244 (Tint.dot)
- scenario: A status item uses a dot with opacity 0 while healthy and a higher opacity while busy → while healthy the transparent dot still removes a circle from the icon under that corner. Zero opacity should leave the original strokes or artwork visible.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: unconditional clear compositing
- confidence: sure

## Clearing a PerchKit tint rewrites the app's title
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:72 (TintPainter.paint)
- scenario: A caller sets button.title to "Ready", applies the documented chip with wrap: .all, then calls perchTint(color: nil) → the title becomes " Ready". Titles with intentional leading or trailing whitespace also lose it. Clearing the tint should restore the caller's title verbatim when no explicit badge replaces it.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: function
- cause: original title normalized into a generated badge
- confidence: sure

## Wrapped PerchKit badges disappear on title-only status items
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:294 (StatusButton.paint)
- scenario: A hand-written status item shows a title or passes badge: "12" and calls perchTint(style: .chip, wrap: .all) without an image → the image mapping never constructs the chip, but wrapsBadge still clears the title. The badge should remain visible, either in the chip or as the button title.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: title suppression assumes a chip was drawn
- confidence: sure

## Mid-gray backgrounds select the lower-contrast ink
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:164 (Tint.ink)
- scenario: A menu row uses icon: {symbol: tray, bg: "#888888"} or a status chip wraps a count on the same opaque background → the brightness cutoff selects white, which has about 3.54:1 contrast; black has about 5.92:1. The documented automatic ink choice should select black.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: brightness cutoff instead of comparing contrast
- confidence: sure

## Status artwork is drawn at a different height than the schema promises
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:23 (MenuIcon.image)
- scenario: A user supplies a 36px-tall PNG for the documented 18pt status icon → on a bar with 24pt thickness it is drawn at 19pt, and it grows further on taller bars. The schema says it is scaled to 18pt with its aspect kept, so artwork sized to its guidance no longer draws at the stated size.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: line
- cause: runtime switched to bar-relative height
- confidence: sure

## A large dot is clipped on narrow artwork
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:237 (Tint.dot)
- scenario: A tall custom asset with a 1:4 aspect ratio uses a large bottom-right dot → on a 24pt bar its image is 4.75pt wide but the dot is 6pt wide. The dot starts at a negative x and the output image clips it. The configured dot should fit in the composed image.
- evidence: read
- severity: low
- fix:
- size: function
- cause: composition bounds assume icon is wider than dot
- confidence: sure

## Invalid hex preferences can replace a valid app tint
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:171 (Tint.base)
- scenario: A user mistypes a defaults tint as "#+12345" → the seven-character string passes the length check and Swift's unsigned radix initializer accepts the leading plus. Prefs.tint then replaces the configured color even though the schema says invalid defaults are ignored. Dynamic menu icon colors also treat this malformed value as a color.
- evidence: read
- severity: low
- fix:
- size: line
- cause: numeric parsing accepts a sign
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 9 findings, files read: 2 -->

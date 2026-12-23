## Each tinted status item can overwrite the glass of every menu in its app
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:332 (MenuGlass.follow)
- scenario: A PerchKit app creates one status item with a blue menu tint and another with a red menu tint. Opening either dropdown invokes both observers on its window, so both write their own tint and appearance regardless of which item owns the menu. Even a second item without menu tint installs a writer that can clear the first item's tint. Each dropdown and its submenus should use the owning item's tint.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/StatusItem.swift, internal/backend/swiftappkit/main.go
- size: design
- cause: process-wide window observation without menu ownership
- confidence: sure

## Removed PerchKit items leave notification registrations behind
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:305 (StatusButton.follow)
- scenario: A hand-written app calls perchTint on an item, removes and releases it, then recreates it when the user enables it again. Each recreation adds three block observers and, on supported macOS, a fourth through MenuGlass.follow. Releasing the weakly captured item and painter leaves the registrations in their notification centers, accumulating callbacks for future notifications.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/StatusItem.swift, internal/backend/swiftappkit/main.go
- size: design
- cause: discarded observer tokens
- confidence: sure

## A chip that wraps the badge drops it when the button has no image
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:293 (StatusButton.paint)
- scenario: A PerchKit app uses a title-only status item and calls perchTint with style .chip, wrap .all and badge "4". The image map produces nil and the title is cleared because the tint wraps the badge, so the count disappears instead of remaining visible. A generated app reaches the same path if its symbol requires a newer macOS than the one running it.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: suppressing the title without drawing a replacement
- confidence: sure

## A fully transparent dot still erases part of the icon
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:244 (Tint.dot)
- scenario: A generated app uses tint {color: red, opacity: 0} or fades a dot to zero with an expression. The transparent dot adds no color but the unconditional clear operation still cuts a hole in the icon or artwork. At zero opacity the base icon should be intact.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: knockout ignores dot opacity
- confidence: sure

## Mid-gray opaque chips choose the lower-contrast text color
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:164 (Tint.ink)
- scenario: Set a chip to "#888888" with opacity 1 and wrap all around a count. The 0.6 cutoff selects white, which has about 3.54:1 contrast on that gray, while black has about 5.92:1. The same choice affects a bg-only colored symbol and an opaque tinted menu. The promised ink that reads better on the color is black.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: fixed threshold on gamma-encoded RGB components
- confidence: sure

## A signed pseudo-hex preference overrides the configured tint
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:173 (Tint.base)
- scenario: Write "#+12345" into the documented tint preference. Swift's unsigned radix parser accepts the leading plus, so the seven-character check passes and the preference turns into "#012345". The schema's hex grammar requires six hex digits, and the documented preference should ignore this value.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: integer parsing accepts a leading plus
- confidence: sure

## Clearing a PerchKit tint rewrites the app's original title
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:73 (TintPainter.paint)
- scenario: A hand-written app sets its button title to "Ready" and applies and clears a tint with badge omitted. The painter stores a trimmed version and the shared paint function prepends a space on every draw, including the clear call, leaving " Ready". Titles with deliberate padding lose that padding too. Clearing should restore the app's title as set.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: function
- cause: using the generated badge formatter for application-owned titles
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 7 findings, files read: 2 -->

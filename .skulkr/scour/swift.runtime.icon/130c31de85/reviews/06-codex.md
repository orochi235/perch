## A glyph tint at zero opacity hides the status symbol
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:232 (Tint.apply)
- scenario: Set a tray icon's tint to `{color: teal, style: glyph, opacity: 0}`, or let a valid opacity expression reach zero. The parser accepts it and the emitter forwards zero. The runtime gives every symbol layer a transparent paint and disables template rendering. A setting for the tint's opacity can therefore make the status icon disappear entirely.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: function
- cause: tint opacity is applied to the replacement ink without retaining the original glyph
- confidence: likely

## Replacing the status menu while it tracks can leave the chip clear
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:366 (StatusButton.track)
- scenario: A PerchKit app replaces or detaches its status menu from a callback while the old menu is tracking. The old menu's begin notification sets open, but its end notification is discarded once the item points elsewhere. On activation redraws the chip stays clear until a currently attached menu completes a tracking cycle. MenuGlass uses the same tracking and can keep styling popup windows after the old menu closes.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: function
- cause: end tracking is matched against the currently attached menu instead of the menu whose begin was accepted
- confidence: sure

## A colored menu symbol picks its foreground contrast before its background's drawing appearance is known
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:55 (MenuIcon.colored)
- scenario: Give a menu row `icon: {symbol: tray, bg: red}` and open it on a menu whose appearance differs from the appearance in force when the menu is constructed, such as a menu with a strong tint that forces Dark Aqua. The automatic black or white foreground is fixed when the image is made, while the system red background resolves inside the drawing closure. The foreground selection can use the other appearance's red rather than the actual patch color, although the schema promises whichever ink reads better on the patch.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: function
- cause: automatic contrast and dynamic background are resolved in different drawing contexts
- confidence: likely

## PerchKit overwrites an app's button opacity even when clearing tint
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:87 (TintPainter.paint)
- scenario: A hand-written app sets its status button's alphaValue to 0.7 to indicate a busy state, applies a tint, and clears it with `perchTint(color: nil)`. StatusButton.paint assigns 1 or 0.55 on every call. The painter preserves only the image and title, so the app's 0.7 is lost, and subsequent menu or application-activation notifications still reset opacity after clearing.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift, internal/backend/swiftappkit/runtime/icon/StatusItem.swift
- size: function
- cause: shared renderer takes ownership of caller opacity without preserving it
- confidence: sure

## PerchKit rewrites a caller's title when the tint leaves it outside the image
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:77 (TintPainter.paint)
- scenario: Set an image and `button.title = "  Ready "` then call `perchTint(color: "teal")` without a badge. The dot changes the image and the title becomes `" Ready"`. The same happens with a chip using the default icon-only wrap. The title already supplied by the caller should stay as given when no explicit badge replaces it and no chip takes it over.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/StatusItem.swift
- size: line
- cause: caller title is trimmed and passed through generated badge spacing
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift

<!-- done: 5 findings, files read: 2 -->

## Replacing a tracked menu can leave the chip permanently transparent
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:366 (StatusButton.track)
- scenario: A PerchKit app switches its status item's menu from A to B while handling an action in A, before A's end-tracking notification. The begin notification from A set the open flag, but the end notification is compared with B and ignored. The chip stays clear after the menu closes until another complete tracking cycle. On macOS 26 the glass observer also stays armed and can tint subsequent unrelated popups.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: end tracking checks the current menu instead of the menu that began tracking
- confidence: sure

## Wrapped multiline status badges are clipped
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:290 (Tint.chip)
- scenario: Set a chip to wrap all and use a status badge expression that reads the output of a watch printing two lines of counts. The emitter passes the text through, and the drawing code measures its height but allocates only the icon height plus four points. It centers the taller text in that shorter image, clipping the badge whose content the spec asks it to render.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: chip height ignores measured text height
- confidence: sure

## A menu that opts out of tint loses its explicit appearance
- where: internal/backend/swiftappkit/runtime/icon/Icon.swift:396 (MenuGlass.follow)
- scenario: In a generated app, enable menu tint only on a failure status rule. On the healthy path the observer is still registered and forces any tracked popup's explicit appearance to nil and its glass tint to nil, including any appearance AppKit set for the popup. The no-tint path should leave AppKit's presentation alone and restore any settings perch previously overrode.
- evidence: read
- severity: low
- fix:
- size: function
- cause: no saved appearance or ownership check for glass overrides
- confidence: likely

## Tinting an image changes the caller's title even when no badge is supplied
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:77 (TintPainter.paint)
- scenario: A library caller sets the image and the title "Ready", then uses the documented perchTint(color:) call. The painter routes the title through the generated-app badge path, which writes " Ready". A title with intentional leading or trailing spaces is also trimmed first. The tint should preserve the caller's title when it stays in the button and badge is omitted.
- evidence: read
- severity: low
- fix:
- size: function
- cause: button titles use the generated badge formatter
- confidence: sure

## A chip applied during menu tracking initially draws its patch
- where: internal/backend/swiftappkit/runtime/icon/StatusItem.swift:78 (TintPainter.paint)
- scenario: A PerchKit app initially draws an untinted status item and first calls perchTint(style: .chip) from a timer while the item's menu is open. Both tracking subscriptions are installed after the begin notification, so menuOpen starts false and the opaque patch draws over the system's selection pill for the rest of that opening. The chip should start with its patch clear.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: design
- cause: a late subscription has no initial tracking state
- confidence: sure

## Files read
internal/backend/swiftappkit/runtime/icon/Icon.swift
internal/backend/swiftappkit/runtime/icon/StatusItem.swift
<!-- done: 5 findings, files read: 2 -->

## A poll can replace the search box while the user is typing
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:90 (Draw.menu)
- scenario: Open an accessory app's search menu just before its next poll and start typing. The poll completion in main.go calls menuNeedsUpdate whenever the status menu already has items. Draw.menu then removes the field and constructs a fresh one, losing the query before Enter. The field should keep its text through the current open session.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/main.go
- size: function
- cause: unconditional row replacement during tracking
- confidence: sure

## Every visible search field schedules itself to take the keyboard
- where: internal/backend/swiftappkit/runtime/menu/Field.swift:48 (FocusView.viewDidMoveToWindow)
- scenario: Open the schema's two-field example via the global hotkey, or open a menu with an each-generated set of fields. Each attached host requests first responder asynchronously, so the last successful request steals the keyboard from the earlier field. The menu should choose an initial field once in menu order.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: function
- cause: each view independently claims initial focus
- confidence: likely

## Search-field indent expressions are accepted and discarded without checking
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:122 (Draw.menu)
- scenario: A row with field: Find, run: [find-job], and indent: 3 draws at the default position. With indent: missingWatch.level it also builds successfully. parseLook accepts indent, checkField omits it, and render/menu.go emits the field before itemLook can lower its indent. The field should honor indent or the build should reject it.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: line
- cause: field variant accepts a look it cannot carry
- confidence: sure

## Dynamic font sizes can render below the documented minimum
- where: internal/backend/swiftappkit/runtime/menu/Look.swift:27 (Look.font)
- scenario: A rows watch declares a numeric zoom or size field and a row uses size: it.size. When the watch reports 4, LowerNumber emits that value directly and the label and badges are drawn using a 4-point base font. The documented positive range starts at 6 points.
- evidence: read
- severity: low
- fix:
- size: line
- cause: one-sided font size clamp
- confidence: sure

## An untyped watch's "NaN" string can crash menu drawing through indent
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:58 (Draw.look)
- scenario: An unshaped JSON watch emits {"level":"NaN"} for an unavailable measurement, and a row uses indent: watchName.data.level. LowerNumber emits .asDouble, whose string branch accepts "NaN" through Double(s). The min/max clamp can leave NaN as the first argument through both calls, and Int conversion traps when the menu is drawn. An unavailable measurement should fall back to level zero.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: integer conversion without a finite-value check
- confidence: sure

## Status menu shortcuts become main-menu shortcuts when a window is open
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:60 (Draw.look)
- scenario: A window app has a Status row with key: cmd+r that runs a refresh command. After opening the mirrored Status menu and dismissing it, pressing Cmd+R in the window can invoke the row through AppKit's main-menu key equivalent dispatch. The schema scopes that shortcut to the open menu.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: tracking-only shortcut installed as a main-menu key equivalent
- confidence: likely

## Multiline badge text is drawn inside a single-line image
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:79 (Badges.pill)
- scenario: A badge interpolates a watch status string with two lines, such as "Deploying\n2 pending". The image height is computed from one font line regardless of the text, while the draw call centers the full text using its measured height. The image cannot contain both lines, so the text is clipped. The badge should lay out both lines or normalize its text before measuring and drawing.
- evidence: read
- severity: low
- fix:
- size: function
- cause: fixed single-line image height
- confidence: likely

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 7 findings, files read: 4 -->

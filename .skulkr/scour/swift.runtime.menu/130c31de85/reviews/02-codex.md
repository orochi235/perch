## A poll can replace the search field while the user is typing
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:90 (Draw.menu)
- scenario: A watch poll starts just before the user opens the status menu and begins typing a query. If its completion runs during menu tracking, the generated controller calls menuNeedsUpdate on the populated menu, and Draw.menu removes the active field and constructs an empty one. The query should survive until submission or closure.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/main.go
- size: function
- cause: unconditional rebuild on poll completion
- confidence: likely

## A search field silently ignores indent
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:122 (Draw.menu)
- scenario: A row with field: Find, run: [find-job, "{{query}}"], and indent: 2 passes checkField and parseLook. The emitter's field branch bypasses itemLook and the runtime field node has no indent to draw. The build should reject an unsupported field option or render the requested indent.
- evidence: read
- severity: low
- fix: internal/spec/menu/menu.go
- size: line
- cause: unsupported field option accepted
- confidence: sure

## A computed font size can fall below the documented minimum
- where: internal/backend/swiftappkit/runtime/menu/Look.swift:27 (Look.font)
- scenario: Set size: stats.data.count on a row with a watch declaring count as int. A count of 1 reaches NSFont at 1 point, making the row unreadable, although the supported positive size range starts at 6 points. Literal sizes are checked at parse time but expression results reach the runtime guard.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: missing lower bound for positive sizes
- confidence: sure

## A medium-gray badge chooses low-contrast white text
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:73 (Badges.pill)
- scenario: Give a badge text Ready and bg "#909090" with no fg. Tint.ink selects white, producing roughly 3.2:1 contrast for small badge text. Black gives roughly 6.6:1 and better satisfies the documented automatic choice.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/icon/Icon.swift
- size: function
- cause: brightness threshold in place of contrast comparison
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 4 findings, files read: 4 -->

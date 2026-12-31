## Repeated fields can submit a draft for a different target after a poll
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:294 (Reuse.action)
- scenario: A repeated search field runs `[search, "{{query == 'query' ? 'all' : it.site}}", "{{query}}"]`. The only row changes from site A to site B while someone has typed "budget". Both closures produce the same command for the probe string "query", so refresh keeps the draft and installs B's closure. Enter searches B with text typed for A. The draft should be cleared.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: action identity sampled with a fixed query
- confidence: sure

## Repeated fields treat canonically equivalent command arguments as the same target
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:326 (Reuse.pairFields)
- scenario: A repeated field runs `[search, "{{it.path}}", "{{query}}"]`. A poll replaces its one row with a path spelled using decomposed accents instead of composed accents. On a case-sensitive Linux server with byte-distinct filenames reached through the command, this can be a different file. Swift's String equality groups the byte-distinct argument arrays together, so the draft is retained and Enter sends it for the other file.
- evidence: read
- severity: low
- fix:
- size: function
- cause: canonical string equality for action arguments
- confidence: sure

## Duplicate submenu titles can discard text even when the field's action survives uniquely
- where: internal/backend/swiftappkit/runtime/menu/Menu.swift:343 (Reuse.pairSubmenus)
- scenario: Two repeated submenus are both titled "Logs", with nested fields running `[grep-job, "{{it.id}}", "{{query}}"]`. While typing for job B, job A exits and its submenu disappears on the next poll. The count mismatch blocks title pairing, then the shared title excludes B from the field-action fallback. If the jobs instead switch positions, positional pairing assigns each parent to the other job and child refresh discards both drafts. B's unique action survives in both cases. The existing `alike` probe expects the draft loss on deletion, contrary to the schema's field refresh rule.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/field_test.go
- size: function
- cause: title matching excludes same-title groups from nested action matching
- confidence: sure

## Reopening a submenu restores its previous search text
- where: internal/backend/swiftappkit/runtime/menu/Field.swift:77 (OpeningFocus.menuDidClose)
- scenario: Open a submenu with a field, type a draft, move to a different submenu, then reopen the first while the parent menu is still tracking. The first submenu's items stay attached and its delegate only resets the focus flag on close, so the field still contains the draft. The schema says the text is gone the next time the menu opens.
- evidence: read
- severity: low
- fix:
- size: function
- cause: submenu lifecycle leaves the field value intact
- confidence: sure

## Pill labels lose leading, trailing and consecutive line breaks
- where: internal/backend/swiftappkit/runtime/menu/Badge.swift:38 (Badges.shown)
- scenario: A dynamic pill text of `"Ready\n\nToday"` renders as `"Ready Today"` instead of replacing each line break with a space. A text containing just a line break and no symbol disappears altogether. Swift's split omits empty subsequences before the pieces are joined.
- evidence: read
- severity: low
- fix:
- size: line
- cause: newline splitting drops empty segments
- confidence: sure

## A search field cannot submit a whitespace-only query
- where: internal/backend/swiftappkit/runtime/menu/Field.swift:55 (FieldItem.enter)
- scenario: A field with `run: [grep, -F, "{{query}}", report.txt]` can search for a literal space. Typing one space and pressing Enter does nothing because the guard trims it before checking emptiness. The schema promises the typed string as one argument and suppresses Enter on an empty field.
- evidence: read
- severity: low
- fix:
- size: line
- cause: emptiness check trims valid query text
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/menu/Badge.swift
internal/backend/swiftappkit/runtime/menu/Field.swift
internal/backend/swiftappkit/runtime/menu/Look.swift
internal/backend/swiftappkit/runtime/menu/Menu.swift

<!-- done: 6 findings, files read: 4 -->

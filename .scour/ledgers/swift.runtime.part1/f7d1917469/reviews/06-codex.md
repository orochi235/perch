## An interpolated open path can pass a NUL to the file URL initializer
- where: internal/backend/swiftappkit/runtime/Actions.swift:42 (Act.refusal)
- scenario: A JSON watch returns a filename such as `report\u0000.txt`, used by `open: "/tmp/{{files.data.name}}"`. Static path validation sees only the template. The resolved path reaches the file URL initializer and workspace without a NUL check, even though the filesystem cannot represent it and a C path can stop at the NUL. The action should refuse the resolved path and alert the user before attempting to open it.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: line
- cause: path validation stops at the template
- confidence: likely

## A preview can mark a working POST field as refused
- where: internal/backend/swiftappkit/runtime/Preview.swift:132 (encoded(_:))
- scenario: A search field posts to `http://localhost:{{query}}/refresh`, letting the user select the port of a local development service. The parser accepts a hole in the port and the running app can POST when the user enters `8080`. Preview substitutes `query` and `http://localhost` as ports, both invalid, then marks the field refused as if no input could work.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: two fixed probes stand in for all possible field inputs
- confidence: sure

## Restart reports that launchd still holds a label after its final lookup timed out
- where: internal/backend/swiftappkit/runtime/Actions.swift:230 (Act.restart)
- scenario: Restart successfully requests bootout. The first lookup still sees the stopping job. The job then exits while launchd is slow to answer, and the last lookup uses up the two-second budget. The timeout is discarded, so the alert says launchd still held the label after two seconds based on the earlier lookup. It should say release could not be confirmed. The action should still avoid bootstrapping without confirmation.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: final lookup timeout leaves the earlier loaded answer in effect
- confidence: sure

## Preview omits the refusal for a run action that resolves to environment assignments only
- where: internal/backend/swiftappkit/runtime/Actions.swift:39 (Act.refusal)
- scenario: With `run: ["{{config.data.command}}"]` and a sample command of `LANG=C`, the build accepts the interpolated argv. The live action refuses to launch because the entire argv sets variables and names no command. The preview returns the action with no refusal, although the refusal is already determined by the resolved argv and requires no process lookup.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: argv rejection is only available inside the process runner
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift

<!-- done: 4 findings, files read: 2 -->

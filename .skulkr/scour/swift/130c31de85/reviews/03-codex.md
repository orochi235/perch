## Poll completion erases a search field while someone is typing
- where: internal/backend/swiftappkit/main.go:133 (emitPoll)
- scenario: Open a menu with the documented GitHub search field and keep typing as a watch poll completes → the menu's field is replaced with a fresh one and the draft is lost. The field should keep the text until submission or dismissal.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: function
- cause: poll completion rebuilds the menu unconditionally once populated, and Draw.menu removes every item before constructing fresh field views
- confidence: sure

## A malformed HTTP watch URL survives the build
- where: internal/backend/swiftappkit/main.go:152 (watchCall)
- scenario: Set a watch to {http: "htps://example.com/health"} and use its .ok in a status rule → build succeeds and the emitted app reports failure on every poll because URLSession cannot GET that scheme. An unsupported static HTTP URL should be rejected when building.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: function
- cause: the HTTP emitter passes the literal directly to the watcher and spec validation never checks HTTP URLs
- confidence: sure

## Preview compilation fails for valid hand-written Swift actions
- where: internal/backend/swiftappkit/preview.go:22 (EmitPreview)
- scenario: Use the documented swift action with a static method defined under menubar/Sources and preview that spec with a sample state → the app can compile, but the preview cannot find the method's type. A preview should show the action row without needing to execute the method.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/emit.go, internal/backend/swiftappkit/render/menu.go
- size: design
- cause: preview uses the app's action reference but compiles only emitted files
- confidence: sure

## Hiding the app leaves its Dock icon up with no visible window
- where: internal/backend/swiftappkit/window.go:43 (emitWindowSetup)
- scenario: Open a dashboard window and choose Hide from its App menu or press Cmd-H → AppKit hides the window directly, bypassing WebWindow.hide, so the generated controller leaves the app regular and its Dock tile stays visible. The Dock tile is documented to follow window presence.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: Dock presence only follows the callbacks invoked by explicit WebWindow show and hide operations
- confidence: likely

## Actual Size can increase the page zoom away from 100 percent
- where: internal/backend/swiftappkit/window.go:94 (emitWindowActions)
- scenario: Set window.zoom to {min: 1.25, max: 2, step: 0.1}, which passes validation. A fresh page starts at 100 percent, then choosing Actual Size sets it to 125 percent because the runtime clamps 1 to the configured minimum. Actual Size and the documented initial zoom should agree, or build should reject a range that excludes them.
- evidence: read
- severity: low
- fix: internal/spec/window.go, internal/backend/swiftappkit/runtime/window/Window.swift
- size: function
- cause: configuration allows zoom bounds that exclude the initial and reset value
- confidence: sure

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 5 findings, files read: 5 -->

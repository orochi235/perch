## Preview status badges bypass the app's single-line normalization
- where: internal/backend/swiftappkit/preview.go:49 (emitDriver)
- scenario: A status badge whose expression reads a command's multiline output can contain a blank line or indentation, such as "ready\n\n  now". The app's StatusButton.paint draws "ready now", but the preview passes the raw badge to frame(), and the website emits that text directly with nowrap styling. Even a command output consisting solely of a newline creates a preview badge element where the app draws no badge.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Preview.swift
- size: line
- cause: preview serializes the badge before draw-time normalization
- confidence: sure

## Static HTTP URLs can pass the build and fail Foundation's URL parser on macOS 13
- where: internal/backend/swiftappkit/window.go:26 (emitWindowMembers), internal/backend/swiftappkit/main.go:164 (watchCall)
- scenario: A quoted URL such as "http://localhost:4747/Monthly Report" passes CheckHTTPURL because Go's net/url accepts the path and can escape it when serializing. Both emitters use the original string. macOS 13, the bundle's declared minimum, uses Foundation's URL parser without the automatic invalid-character encoding introduced in macOS 14. The dashboard falls back to file:/// and the HTTP watch returns a failed default outcome without a request. The build should normalize the static URL or reject it.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go, internal/spec/window.go, internal/spec/watch/validate.go
- size: function
- cause: discarded parsed URL
- confidence: likely

## Files read

internal/backend/swiftappkit/emit.go
internal/backend/swiftappkit/hotkey.go
internal/backend/swiftappkit/main.go
internal/backend/swiftappkit/preview.go
internal/backend/swiftappkit/window.go

<!-- done: 2 findings, files read: 5 -->

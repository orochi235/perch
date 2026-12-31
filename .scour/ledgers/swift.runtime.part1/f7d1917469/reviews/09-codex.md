## A field preview can report a duplicate key for a POST that accepts other input
- where: internal/backend/swiftappkit/runtime/Preview.swift:129 (encoded(_:))
- scenario: Give a POST field the body `{query: 1, "http://localhost": 2, "{{query}}": 3}` and a valid fixed URL. The preview tries `query` and `http://localhost`, both of which collide, so it marks the action refused. Typing `name` in the app sends the request successfully. A refusal specific to the typed text should not be reported as inherent to the field.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/render/render.go, internal/backend/swiftappkit/runtime/menu/Menu.swift
- size: design
- cause: two sample inputs stand in for every possible input
- confidence: sure

## A POST URL with an out-of-range interpolated port passes the runtime preflight
- where: internal/backend/swiftappkit/runtime/Actions.swift:44 (Act.refusal(_:))
- scenario: Use `post: {url: "http://localhost:{{svc.data.port}}/reload"}` with an integer port in the watch shape. A service reporting `65536` produces a URL whose scheme and host pass the Foundation checks here. The preview says it sends a POST, and the app hands the unusable endpoint to URLSession. The runtime should refuse the expanded port just as the parser refuses the same port written literally.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/http_test.go
- size: line
- cause: runtime and build-time URL checks enforce different port rules
- confidence: likely

## A colon in the first component of a relative file path makes Open treat it as a URL
- where: internal/backend/swiftappkit/runtime/Actions.swift:59 (Act.open(_:then:))
- scenario: A command-backed file picker returns the repo-relative path `reports:2026/summary.pdf`, and an item opens it with `open: "{{it.path}}"`. Foundation reads `reports` as a URL scheme. The app passes that URL to Launch Services and fails if no handler is registered, even though the PDF exists under the app's configured working directory. The corresponding absolute path opens the PDF.
- evidence: read
- severity: low
- fix: docs/schema.md
- size: function
- cause: scheme detection takes precedence over an existing relative file
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift
<!-- done: 3 findings, files read: 2 -->

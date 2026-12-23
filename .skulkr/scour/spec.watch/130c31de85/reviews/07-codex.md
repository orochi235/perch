## A JSON field named rawValue produces an invalid Swift enum
- where: internal/spec/watch/validate.go:82 (validateType)
- scenario: A JSON watch declares `shape: {rawValue: string}` to read an API field. The field passes validation and can be selected in CEL, but the emitter declares `case rawValue` in a String-backed CodingKeys enum, where Swift reserves that case name for its raw-value machinery. The documented shape field should work in the compiled app.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/shapes.go
- size: function
- cause: JSON field names reused as raw enum case identifiers
- confidence: sure

## File watches accept paths that cannot name a file
- where: internal/spec/watch/watch.go:140 (watchFromRaw)
- scenario: A double-quoted YAML path such as `exists: "/tmp/ready\0.old"` contains a decoded NUL. The nonblank string passes the build and is handed to FileManager even though the full path cannot name a file. The same is true for an explicit launchagent plist path. Both should be rejected at build time, as a NUL in a run argument already is.
- evidence: read
- severity: low
- fix: internal/spec/watch/validate.go
- size: line
- cause: file paths checked only for nonblank text
- confidence: sure

## HTTP watches accept a port outside the TCP range
- where: internal/spec/watch/validate.go:55 (Watch.Validate)
- scenario: A typo such as `http: http://localhost:80800/health` passes Go URL parsing and the scheme and hostname checks. The Swift watch cannot make a request to TCP port 80800 and returns a failed outcome on every poll. The invalid endpoint should be reported while building the app.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go
- size: line
- cause: URL validation omits the numeric port range
- confidence: sure

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 3 findings, files read: 3 -->

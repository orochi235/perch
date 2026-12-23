## Shape field rawValue generates an invalid Swift raw-value enum
- where: internal/spec/watch/validate.go:83 (validateType)
- scenario: Declare `shape: {rawValue: string}` on a JSON watch. The field passes validation, then the emitter writes `case rawValue` in a `String`-backed CodingKey enum, where Swift reserves that name for the synthesized raw-value property. The app fails to compile even though the field is an ordinary JSON key permitted by the schema. Generate a safe case identifier and preserve `rawValue` as its serialized spelling.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/shapes.go
- size: function
- cause: JSON field names reused as raw enum cases
- confidence: sure

## Exists and plist watches accept impossible paths containing NUL
- where: internal/spec/watch/watch.go:141 (watchFromRaw)
- scenario: Set `exists: "/tmp/ready\0suffix"` or use the same value for a launchagent watch's `plist:`. YAML decodes the escape into a NUL and watch parsing accepts it. The emitter forwards the string to Foundation file operations, although no file can have that path. The build should reject it, as it does for a NUL in command argv.
- evidence: read
- severity: low
- fix: internal/spec/watch/validate.go
- size: line
- cause: path validation only checks for blank text
- confidence: sure

## HTTP watches accept ports outside the TCP port range
- where: internal/spec/watch/validate.go:55 (Watch.Validate)
- scenario: Mistype an HTTP watch URL as `http://127.0.0.1:80800/health`. Go URL parsing accepts a decimal port and the host check succeeds, so the build emits a watch for an endpoint that cannot be contacted. The build should flag the invalid port.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go
- size: function
- cause: parsed port is never range-checked
- confidence: sure

## A run watch can treat its command name as an env assignment
- where: internal/spec/watch/validate.go:50 (Watch.Validate)
- scenario: Write `run: [MODE=production, my-tool]` while configuring a poller. The parser accepts the first element as the command, but the generated watch invokes `/usr/bin/env` with the whole list, so env treats that element as an assignment and runs the second element. With just `[MODE=production]`, env instead prints the process environment and returns success. The schema says the first element is the command, so the build should reject this unsupported form or run the first element literally.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go, internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: command argv passed through env's option and assignment parser
- confidence: sure

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 4 findings, files read: 3 -->

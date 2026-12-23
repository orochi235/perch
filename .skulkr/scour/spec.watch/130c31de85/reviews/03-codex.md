## Watches accept multiple source keys when one value is empty
- where: internal/spec/watch/watch.go:98 (watchFromRaw)
- scenario: `worker: {run: [worker, status], http: ""}` can result from clearing an old endpoint while switching to a command. The build accepts it and emits a run poll. The schema selects the source by key presence and requires exactly one source, so the build should identify the conflicting keys.
- evidence: read
- severity: medium
- fix: internal/spec/watch/watch.go
- size: function
- cause: decoded zero values stand in for key presence
- confidence: sure

## Unsupported watch qualifiers are silently accepted at their zero values
- where: internal/spec/watch/watch.go:98 (watchFromRaw)
- scenario: `disk: {exists: /Volumes/Backup, json: false}` builds and emits an existence check even though the schema explicitly rejects the JSON key on exists watches. Similarly, an empty `timeout` or `plist` is ignored on an HTTP watch, and an explicit empty run timeout selects one minute instead of being rejected as an invalid duration.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: function
- cause: qualifier validation tests values instead of key presence
- confidence: sure

## Malformed HTTP watch URLs survive the build
- where: internal/spec/watch/validate.go:41 (Watch.Validate)
- scenario: `health: {http: "localhost:8080/health"}` omits the scheme delimiter and passes validation. Lowering only binds the watch fields, and the emitter forwards the string to URLSession, which cannot GET an HTTP endpoint from it. The menu sees a failed poll indefinitely where the build should flag the invalid HTTP URL.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: function
- cause: no validation of HTTP scheme and host
- confidence: sure

## A run watch can build with an empty executable
- where: internal/spec/watch/validate.go:49 (Watch.Validate)
- scenario: `worker: {run: ["", status]}` after clearing the executable value passes the length check. The emitted poll hands an empty command name to `/usr/bin/env` and fails every time. The build should require a command while still permitting empty arguments after it.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: line
- cause: argv validation checks only the slice length
- confidence: sure

## Watch decoding accepts YAML scalars of the wrong type
- where: internal/spec/watch/watch.go:79 (Parse)
- scenario: `disk: {exists: false}` decodes to the path string `"false"` and emits a file check. Likewise, `run: [tool, 123]` passes the numeric value as the string `"123"`. Both pass KnownFields, which checks field names but does not prevent yaml.v3 scalar coercion. The build should reject these values where the schema requires strings.
- evidence: read
- severity: medium
- fix: internal/spec/watch/watch.go
- size: function
- cause: permissive YAML scalar decoding
- confidence: sure

## A valid watch name can produce a Swift type name beginning with a digit
- where: internal/spec/watch/validate.go:43 (Watch.Validate)
- scenario: `_1password: {run: [op, --version]}` satisfies the documented watch-name rule and passes build validation. The emitter strips the leading underscore when deriving the result type, yielding `struct 1passwordResult`, which Swift cannot compile. The emitter should preserve a legal initial character for that accepted name.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/shapes.go
- size: line
- cause: type-name derivation strips the leading identifier character
- confidence: sure

## A blank YAML run argument disappears and shifts later arguments
- where: internal/spec/watch/watch.go:79 (Parse)
- scenario: A watch with `run: [status-tool, --profile, null, --json]` can result from an unset profile in generated YAML. yaml.v3 omits the null entry when decoding into a string slice, so the emitted argv places `--json` in the missing profile's position. The build should reject the non-string entry before producing a different command line.
- evidence: read
- severity: medium
- fix: internal/spec/watch/watch.go
- size: function
- cause: YAML slice decoding drops null string elements
- confidence: sure

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 7 findings, files read: 3 -->

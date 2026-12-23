## Run watches accept command names that the runtime consumes as env syntax
- where: internal/spec/watch/validate.go:49 (Watch.Validate)
- scenario: With a PATH executable named `report=latest`, `run: [report=latest]` builds. Watcher.run prepends `/usr/bin/env`, which treats the command as an environment assignment and prints the environment instead of starting the executable. The declared command should run, or the build should reject a command the launcher cannot dispatch.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: argv forwarded through env's command parser
- confidence: sure

## Watch argv holes are passed literally to the command
- where: internal/spec/watch/watch.go:134 (watchFromRaw)
- scenario: Following the watch section's argv-hole description, write `run: [echo, "{{invalid.field}}"]`. The watch accepts the hole without checking its expression, and the Swift emitter passes the braces and expression as literal argument text to echo. A bad expression should fail the build, and a supported hole should produce one evaluated argument.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/main.go, docs/schema.md
- size: design
- cause: watch arguments bypass CEL lowering
- confidence: sure

## A watch can build with a path containing a NUL
- where: internal/spec/watch/watch.go:141 (watchFromRaw)
- scenario: With `exists: "/tmp/report\0.json"` or a LaunchAgent override `plist: "/tmp/worker\0.plist"`, the build accepts a path that cannot name a filesystem entry. The Swift runtime forwards it to FileManager and the LaunchAgent bootstrap argv rejects it outright if invoked. The build should reject both path values at their keys, as it does a NUL in run argv.
- evidence: read
- severity: low
- fix: internal/spec/watch/watch.go
- size: function
- cause: path parsing checks blankness and type but omits NUL validation
- confidence: sure

## An HTTP watch accepts a port outside the TCP port range
- where: internal/spec/watch/validate.go:54 (Watch.Validate)
- scenario: `http: http://localhost:65536/health` passes Go URL parsing and the scheme and hostname checks. The emitted watch cannot contact the specified endpoint, so it only reports failure. A statically invalid port should be a build error.
- evidence: read
- severity: low
- fix: internal/spec/node/url.go
- size: function
- cause: URL validation accepts any decimal port
- confidence: sure

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 4 findings, files read: 3 -->

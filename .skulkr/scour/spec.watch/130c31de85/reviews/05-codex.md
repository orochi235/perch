## Run watch arguments display CEL holes literally
- where: internal/spec/watch/watch.go:134 (watchFromRaw)
- scenario: A run watch with `run: [printf, "%s", "{{1 + 1}}"]` prints the literal hole. The watch reference describes holes in argv as one interpolated element, so this should print `2`. The parser keeps raw strings and the backend emits them directly through `swift.Array`, so even a malformed hole is accepted at build time.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/main.go, internal/celswift
- size: design
- cause: watch argv bypasses template lowering
- confidence: sure

## NUL in an exists or plist path reaches the generated app
- where: internal/spec/watch/watch.go:140 (watchFromRaw)
- scenario: An `exists: "/tmp/ready\0old"` watch or a launchagent with the same value in `plist:` passes validation even though the path cannot name a filesystem entry. The emitted app passes the string to its filesystem check and cannot watch the specified entry. The build should reject the impossible path, as it already does for NUL in argv.
- evidence: read
- severity: low
- fix: internal/spec/watch/validate.go
- size: function
- cause: path validation checks only whether the string is blank
- confidence: sure

## A run watch can succeed without running its named command
- where: internal/spec/watch/validate.go:49 (Watch.Validate)
- scenario: `run: [MODE=ready]` passes the argv checks. The runtime prepends `/usr/bin/env`, which consumes the first element as an environment assignment, prints the environment and exits successfully without running a command. The specified first element should be resolved as the executable or the build should reject it.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: executable name is interpreted as an env operand
- confidence: sure

## YAML merge keys work in watch options but fail in shapes
- where: internal/spec/watch/shape.go:85 (parseType)
- scenario: With `run: [tool]`, `json: true` and `shape: {<<: {id: string}, name: string}`, the parser creates a field literally named `<<` and validation rejects it. The same merge syntax in the enclosing watch mapping is applied by the strict YAML decoder. Applying the merge inside the shape would declare `id` and `name`, so CEL and Swift could consume both fields.
- evidence: read
- severity: low
- fix:
- size: function
- cause: shape traversal treats YAML merge keys as field names
- confidence: sure

## An out-of-range HTTP port passes build validation
- where: internal/spec/watch/validate.go:54 (Watch.Validate)
- scenario: A local health check with `http: http://127.0.0.1:65536/health` passes because Go's URL parser accepts the numeric port and the helper checks only scheme and hostname. The emitted URLSession watch cannot contact that port and presents a failed poll. The build should flag the invalid endpoint.
- evidence: read
- severity: low
- fix: internal/spec/node/url.go
- size: line
- cause: URL validation omits the port range
- confidence: sure

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 5 findings, files read: 3 -->

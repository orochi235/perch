## Empty kind values bypass the exactly-one-kind check
- where: internal/spec/watch/watch.go:105 (watchFromRaw)
- scenario: A watch with `{run: [uptime], http: ""}` builds and polls uptime. The spec carries two kind keys and should fail to build, just as it would if the HTTP value were nonempty.
- evidence: read
- severity: medium
- fix: internal/spec/watch/watch.go
- size: function
- cause: kind selection counts nonzero decoded values instead of keys
- confidence: sure

## Empty qualifier values bypass kind restrictions and timeout validation
- where: internal/spec/watch/watch.go:121 (watchFromRaw)
- scenario: `{exists: /tmp/ready, timeout: "", plist: ""}` builds even though neither qualifier is allowed on an exists watch. On a run watch `timeout: ""` silently selects one minute even though an explicitly supplied timeout must be a duration.
- evidence: read
- severity: low
- fix: internal/spec/watch/watch.go
- size: function
- cause: empty qualifiers and omitted qualifiers have the same representation
- confidence: sure

## Unsupported json qualifiers are accepted when set to false
- where: internal/spec/watch/validate.go:52 (Watch.Validate)
- scenario: `{exists: /tmp/ready, json: false}` and `{launchagent: dev.example.worker, json: false}` build and silently ignore the qualifier. The schema restricts the json key to run and HTTP watches and explicitly says supplying it on an exists watch is an error.
- evidence: read
- severity: low
- fix: internal/spec/watch/watch.go
- size: function
- cause: boolean value is checked without tracking key presence
- confidence: sure

## HTTP watches accept endpoints without a scheme
- where: internal/spec/watch/validate.go:41 (Watch.Validate)
- scenario: `http: localhost:8080/health` builds. The string is sent unchanged through watchCall to Watcher.http, where URLSession cannot perform an HTTP GET from it. A missing scheme in a static endpoint should fail the build.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: function
- cause: HTTP endpoint is never validated
- confidence: sure

## Run watches accept an empty executable name
- where: internal/spec/watch/validate.go:49 (Watch.Validate)
- scenario: `run: ["", "--json"]` passes the length check and emits a poll that calls /usr/bin/env with an empty command name every time. The malformed argv should fail the build.
- evidence: read
- severity: medium
- fix: internal/spec/watch/validate.go
- size: line
- cause: only the argv length is checked
- confidence: sure

## Null argv elements disappear before validation
- where: internal/spec/watch/watch.go:79 (Parse)
- scenario: `run: [printf, '%s:%s', , ready]` can be written with an explicit `null` in place of the empty slot: `run: [printf, '%s:%s', null, ready]`. yaml.v3 skips the null when decoding into []string, so the app passes ready as the first format argument and prints `ready:`. The list should fail to build because one element is not a string.
- evidence: read
- severity: medium
- fix: internal/spec/watch/watch.go
- size: function
- cause: decoding into []string discards null elements
- confidence: likely

## Shape field names can shadow the types used by their Swift decoder
- where: internal/spec/watch/validate.go:82 (validateType)
- scenario: A shape with `{String: string}` accepts String as a field and emits a property named String, followed by a decoding initializer that uses `c.decode(String.self, forKey: .String)`. The unqualified String in that expression resolves to the instance property and Swift cannot use its value as a metatype. The documented identifier should work even when it matches a Swift type name.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/swift/shapes.go
- size: function
- cause: emitted decoder refers to types by unqualified names in instance scope
- confidence: likely

## Files read

internal/spec/watch/shape.go
internal/spec/watch/validate.go
internal/spec/watch/watch.go

<!-- done: 7 findings, files read: 3 -->

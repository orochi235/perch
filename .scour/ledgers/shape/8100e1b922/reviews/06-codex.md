## One non-object sample makes a mixed sample set look like it printed any
- where: internal/shape/infer.go:90 (inferType)
- scenario: Run `perch shape --sample healthy.json --sample failing.json` with `{"jobs":[]}` in the first file and `null` or `[]` in the second. The object and non-object unify to `any`, so the error claims the command printed an `any`. Validate each sample's top-level kind before merging so the error identifies the offending sample and its actual kind.
- evidence: read
- severity: low
- size: function
- cause: root kind checked after widening
- confidence: sure

## Non-UTF-8 input can produce a successful shape for JSON the HTTP watcher cannot read
- where: internal/shape/infer.go:131 (parseDocument)
- scenario: Save an HTTP response body containing a legacy-encoded name, such as `{"name":"André"}` with the final é encoded as a single byte E9, and pass it to `perch shape --sample`. Go's JSON decoder replaces invalid UTF-8 inside the string and inference succeeds with `name: string`. The HTTP poller converts that same body with Swift's strict UTF-8 initializer, yielding empty output, and the generated shape falls back to an empty name. Inference should reject the invalid UTF-8 sample as invalid JSON.
- evidence: read
- severity: low
- size: line
- cause: permissive JSON string decoding
- confidence: sure

## The YAML key limit is measured in bytes instead of characters
- where: internal/shape/infer.go:192 (parseObject)
- scenario: A JSON object uses a 400-character Chinese title as a key, as can happen in a dictionary keyed by display labels. The quoted YAML spelling is 402 characters but over 1024 bytes. Inference rejects it as too long for YAML. The YAML scanner counts characters, so inference can print the key and let perch build report the unsupported field name at its declaration, as it does for shorter keys with the same characters.
- evidence: read
- severity: low
- size: line
- cause: byte length used for YAML character limit
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 3 findings, files read: 1 -->

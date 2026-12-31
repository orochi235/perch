## A UTF-8 BOM prevents inference from an otherwise valid sample
- where: internal/shape/infer.go:132 (parseDocument)
- scenario: Save a JSON object such as `{"jobs":[]}` with Windows PowerShell 5.1's UTF-8 encoding and pass it to the documented `perch shape --sample` command. The leading UTF-8 BOM reaches Go's JSON tokenizer, which rejects it before reading the object. The generated watcher passes UTF-8 text to Foundation's BOM-aware JSONDecoder. Shape inference should accept the same sample.
- evidence: read
- severity: low
- fix:
- size: line
- cause: leading BOM passed through to the Go JSON decoder
- confidence: likely

## A non-object sample is reported as the merged type instead of its own type
- where: internal/shape/infer.go:90 (inferType)
- scenario: Run `perch shape --sample healthy.json --sample failing.json` with `{"jobs":[]}` in the first file and `[]` in the second. Merging an object with a list yields `any`, so the error claims the source printed an `any`. Neither source did. The list sample should be diagnosed as a list before merging it with the object.
- evidence: read
- severity: low
- fix:
- size: function
- cause: root kind checked after unification
- confidence: sure

## Multibyte keys hit the YAML key limit before reaching 1024 characters
- where: internal/shape/infer.go:192 (parseObject)
- scenario: Infer from a sample whose object has a key made of 600 repetitions of `é`, such as an object keyed by user-supplied labels. The quoted spelling has 602 characters and 1202 bytes. Inference rejects it as exceeding YAML's 1024-character limit even though the quoted key fits. It should render the key and let the build report the unsupported field name on its own line, as it does with shorter non-identifier keys.
- evidence: read
- severity: low
- fix:
- size: line
- cause: byte length used for a character limit
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 3 findings, files read: 1 -->

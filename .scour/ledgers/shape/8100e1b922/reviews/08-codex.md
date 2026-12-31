## Shape inference rejects top-level lists and scalars supported by declared shapes
- where: internal/shape/infer.go:92 (inferType)
- scenario: Run `perch shape --sample jobs.json` on `[{"id":"j1"}]` → inference rejects the sample as a list, although `shape: [{id: string}]` builds and lets `each:` iterate over the watch's `.data`. The schema allows lists and scalars, and the backend's list-watch cases in internal/backend/swiftappkit/use_test.go already exercise this configuration. The inference test expecting rejection assumes a restriction the parser and emitter do not impose.
- evidence: read
- severity: medium
- fix: internal/shape/block_test.go, cmd/perch/main.go
- size: function
- cause: object-only validation and rendering
- confidence: sure

## Shape inference accepts a lone surrogate that Swift cannot decode as a string
- where: internal/shape/infer.go:131 (parseDocument)
- scenario: Infer from an external command that emits `{"title":"\ud83d"}`, for example after truncating a string at a UTF-16 code-unit boundary. Go's JSON tokenizer replaces the lone high surrogate with U+FFFD and inference emits `title: string`. Swift's JSONDecoder rejects the escape when decoding the string, and the emitted field decoder falls back to an empty string. Inference should flag the incompatible sample instead of writing a declaration that makes the title disappear.
- evidence: read
- severity: low
- size: function
- cause: JSON tokenizer silently repairs unpaired surrogate escapes
- confidence: likely

## Files read

internal/shape/infer.go

<!-- done: 2 findings, files read: 1 -->

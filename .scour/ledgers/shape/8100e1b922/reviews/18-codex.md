## A saved UTF-16 HTTP response cannot be used to infer its watch's shape
- where: internal/shape/infer.go:220 (readable)
- scenario: An internal HTTP endpoint returns a UTF-16LE JSON body with a BOM and declares its charset. The HTTP watch's text decoder honors the charset, and the built app can read the resulting JSON. Saving the original response body and passing it to the documented `perch shape --sample` command fails on the UTF-16 BOM before the same JSON can be parsed. The BOM identifies the encoding without needing the saved response headers.
- evidence: read
- severity: low
- fix:
- size: function
- cause: UTF-8 validation runs before BOM-based encoding detection
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 1 findings, files read: 1 -->

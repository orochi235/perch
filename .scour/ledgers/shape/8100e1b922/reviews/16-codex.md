## A malformed sample is reported without identifying which sample failed
- where: internal/shape/infer.go:106 (inferType)
- scenario: Run the documented repeated-sample command with a valid healthy.json and a failing.json truncated during capture. The shape command prints only the decoder's EOF error, with no sample number or filename. Include the sample number using the same ordering the command already reports for root-type mismatches, so the user can locate the input that failed.
- evidence: read
- severity: low
- fix: none
- size: line
- cause: parse errors returned without sample context
- confidence: sure

## An unsigned 64-bit ID can infer a double that silently changes the ID
- where: internal/shape/infer.go:288 (parse)
- scenario: Sample JSON from a tool that exposes unsigned 64-bit IDs as JSON numbers, such as a Rust tool serializing a u64 with serde_json. With {"id":18446744073709551615}, Int64 fails and inference emits id: double. The generated field decodes as Swift Double and holds 18446744073709551616, so interpolating the field into an Open URL cannot send the sampled ID. Inference should report that the integer cannot be represented exactly by the runtime types. The runtime's any decoder also falls back to Double outside the signed range.
- evidence: read
- severity: medium
- fix: none
- size: function
- cause: out-of-range integers treated as floating-point literals
- confidence: sure

## Files read

internal/shape/infer.go

<!-- done: 2 findings, files read: 1 -->

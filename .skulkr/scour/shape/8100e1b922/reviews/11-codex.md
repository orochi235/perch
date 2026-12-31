## Inference silently rounds unsigned 64-bit IDs
- where: internal/shape/infer.go:287 (parse)
- scenario: Run `perch shape --sample` on a machine inventory that encodes an unsigned 64-bit inode or ID as a JSON number, such as `{"inode":9223372036854775809}`. The signed parse fails and inference emits `inode: double`. The generated watch decodes it as Swift `Double`, so a menu displaying or passing the ID to a command uses a different number. Inference should report that it cannot represent this integer exactly.
- evidence: read
- severity: low
- fix:
- size: function
- cause: signed integer overflow treated as a floating-point literal
- confidence: sure

## Deep array samples can produce YAML that perch cannot read
- where: internal/shape/infer.go:338 (parseArray)
- scenario: Pass a generated JSON sample containing 10,001 singleton arrays around the number `1` to `perch shape --sample`. Inference consumes the arrays through the streaming token API and prints them as a nested flow sequence. Pasting that declaration into a watch makes `perch build` reject it because yaml.v3 caps flow depth at 10,000. Inference should reject the sample with a nesting diagnostic before printing the declaration.
- evidence: read
- severity: low
- fix:
- size: design
- cause: unbounded inference nesting exceeds the shape parser's limit
- confidence: likely

## Files read

internal/shape/infer.go

<!-- done: 2 findings, files read: 1 -->

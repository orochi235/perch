## Ordering treats untyped JSON booleans as numbers when the other operand is typed
- where: internal/celswift/coerce.go:20 (lowerComparison)
- scenario: An unshaped JSON watch returns {"ready":true,"zero":0}. A menu row guarded by `raw.data.ready > 0` appears, while the same test against `raw.data.zero` hides it. The mixed int branch emits `JSONValue.order(Int)`, which converts true to 1 via asInt. A typed double threshold also converts true to 1 via asDouble, while the two-untyped branch has no order for a boolean. The schema says ordering never orders bools, so both mixed guards should fail to match.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift
- size: function
- cause: mixed ordering uses scalar coercions that erase the JSON kind
- confidence: sure

## A dynamic URL prefix makes repeated query holes expand exponentially
- where: internal/celswift/template.go:40 (LowerURL)
- scenario: A search field uses `open: "{{settings.data.base}}/compare?left={{query}}&right={{query}}"` to fill both sides of a comparison, where the watch supplies the URL base. The generated Swift puts the entire already-lowered prefix into each Act.urlQuery call. The second query hole embeds another copy of the first Act.urlQuery call, and each additional hole doubles the accumulated source and runtime encoding work. A generated comparison URL with 20 query slots produces over a million calls in the emitted expression. The prefix needs to be resolved once per submission and each slot encoded once.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: expanded query holes are recursively copied into later scheme checks
- confidence: sure

## The expression reference promises literals that the lowerer rejects
- where: internal/celswift/lower.go:138 (lower)
- scenario: A menu guard `worker.out in ['ready', 'running']` uses only membership and a CEL list literal. The schema's supported subset lists literals without excluding lists or maps, but the build errors before lowering membership because ListKind is always rejected. Map literals are rejected by the next branch. The reference should identify the supported literal kinds if these forms are intentionally excluded.
- evidence: read
- severity: low
- fix: docs/schema.md, docs/superpowers/specs/2026-09-05-perch-design.md
- size: line
- cause: the reference describes literal support more broadly than the lowerer
- confidence: sure

## Files read

internal/celswift/calls.go
internal/celswift/coerce.go
internal/celswift/env.go
internal/celswift/lower.go
internal/celswift/template.go

<!-- done: 3 findings, files read: 5 -->

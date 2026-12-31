## Build recovery deletes authored directories that share the staging prefix
- where: internal/project/project.go:239 (recoverKilled)
- scenario: Keep a manual backup of generated Swift under menubar/.perch-build-backup/ before rebuilding. The next perch build on a local Mac classifies the backup as a killed build's staging directory and recursively deletes it, even when Generated is present. The documented replacement boundary protects authored files outside Generated.
- evidence: read
- severity: medium
- fix: internal/project/project_test.go
- size: design
- cause: staging ownership inferred from a filename prefix
- confidence: sure

## Build misses case-only collisions between Greek artwork filenames
- where: internal/project/project.go:159 (checkDistinct)
- scenario: A checkout on a case-sensitive volume contains ΟΣ.png and ος.png in menubar/Icons, with a symbol for app.icon. These names differ only by case, including final sigma. strings.ToLower turns the capital sigma into ordinary lowercase sigma and leaves final sigma as-is, so perch build accepts and carries both despite the documented case-collision check applying to every bundled PNG.
- evidence: read
- severity: low
- fix: internal/project/project_test.go
- size: function
- cause: lowercase keys used in place of case folding
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 2 findings, files read: 1 -->

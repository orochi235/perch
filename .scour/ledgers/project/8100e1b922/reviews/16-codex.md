## Build cleanup deletes directories it did not create
- where: internal/project/project.go:239 (recoverKilled)
- scenario: Keep an authored backup in menubar/.perch-build-backup alongside a valid spec and Generated/. The next build recursively deletes the backup even if it contains no staging files. Cleanup should remove only staging directories created by perch.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: design
- cause: a name prefix is the only staging ownership check
- confidence: sure

## Recovery can restore an older build and discard the latest published Swift
- where: internal/project/project.go:276 (newestLast)
- scenario: The same project is built over a share without lock service from two Macs. One two-rename build puts the previous Generated tree in next.last and is killed. Another build publishes new Swift, then a third sets that tree aside and is killed. If the newer tree has an earlier directory mtime, for example because the second Mac's clock is behind, the next build with locks recovers the old tree and deletes the newer tree. If writing the new build fails, the recovered Swift should be the most recently published version.
- evidence: read
- severity: low
- fix: internal/project/project.go, internal/files/replace.go
- size: design
- cause: generated directory mtime is used as the replacement order
- confidence: sure

## Recovery proceeds after failing to inspect the only backup
- where: internal/project/project.go:271 (newestLast)
- scenario: A two-rename build dies with Generated only in .perch-build-*/next.last. A group member running the next build can write menubar/ but cannot list the original builder's private staging directory. Recovery silently treats the backup as absent, attempts cleanup and proceeds to generate new files. A successful build then leaves the stranded backup outside Generated, and a failed build still leaves Generated missing. Recovery should fail and identify the inaccessible staging directory before attempting cleanup or replacement.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: function
- cause: staging discovery ignores directory and entry inspection errors
- confidence: sure

## Build accepts PNG filenames that differ only in case for Greek final sigma
- where: internal/project/project.go:159 (checkDistinct)
- scenario: A case-sensitive checkout has Icons/ΦΩΣ.png and Icons/φως.png as unreferenced artwork, and the spec uses an SF Symbol. Both PNGs are collected for bundling, but strings.ToLower makes the first name φωσ.png and leaves the second as φως.png, so perch build accepts the pair. The schema requires a build error for PNG names that differ only in case even when neither is referenced.
- evidence: read
- severity: low
- fix: internal/project/project.go
- size: function
- cause: lowercasing does not identify all Unicode case equivalents
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 4 findings, files read: 1 -->

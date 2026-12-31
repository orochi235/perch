## Crash recovery can restore a partially deleted build over the last complete build
- where: internal/project/project.go:276 (newestLast)
- scenario: On a volume with locks but without directory exchange, kill a build while its cleanup is deleting files from the old next.last directory after publishing Generated. The next build can also be killed in recoverKilled while cleaning that directory, but even without that second kill, cleanup can fail and the build proceeds. If a later build is killed between the two publish renames, recovery sees both backups. Deleting entries updated the obsolete backup's directory mtime, so recovery can restore that incomplete tree and delete the complete one. Recovery should select the tree set aside by the interrupted publish.
- evidence: read
- severity: medium
- fix: internal/files/replace.go
- size: design
- cause: directory mtime used as replacement order
- confidence: sure

## An invalid spec prevents the next build from restoring Generated after a kill
- where: internal/project/project.go:200 (Project.Lock)
- scenario: On a volume with locks but without directory exchange, a build is killed after moving Generated aside. The user edits menubar.yaml and introduces a typo before running perch build again. The CLI exits from Load or Emit before calling Lock, so Generated is still missing and the backup remains staged. The documented next-build recovery should restore the previous Swift even when the new spec fails validation.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: recovery runs after spec loading and emission
- confidence: sure

## Recovery leaves the previous build missing on volumes without advisory locks
- where: internal/project/project.go:212 (Project.Lock)
- scenario: A project lives on a network volume that offers neither flock nor directory exchange. perch builds there using the fallback publish, and a kill between its two renames leaves Generated in next.last. Even when nobody else is building, later invocations skip recovery every time because flock is unsupported. A later successful build can recreate Generated, but the stranded staging directories keep accumulating and a failed build leaves Generated missing.
- evidence: read
- severity: low
- fix: internal/files/lock_darwin.go, internal/files/replace.go
- size: design
- cause: recovery depends on an available advisory lock
- confidence: sure

## Recovery removes authored directories that share the staging prefix
- where: internal/project/project.go:239 (Project.recoverKilled)
- scenario: A project keeps a hand-written build helper or cache in menubar/.perch-build-tools. The next perch build treats that directory as an abandoned stage and recursively removes it, even if perch has never built the project before. The documented generated-directory boundary should protect authored directories.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: staging ownership inferred from a name prefix
- confidence: sure

## Icon collision checks miss Greek names that differ only in case
- where: internal/project/project.go:159 (checkDistinct)
- scenario: A checkout on a case-sensitive volume contains Icons/ΟΣ.png and Icons/ος.png. Both are valid PNGs and neither needs to be referenced. Greek capital sigma and final sigma are case equivalents, but Go's strings.ToLower maps the first basename to οσ.png and leaves the second as ος.png. perch build succeeds even though the schema promises to reject case-only filename pairs before bundling.
- evidence: read
- severity: low
- fix:
- size: function
- cause: lowercase conversion used in place of case folding
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 5 findings, files read: 1 -->

## Build cleanup can delete a directory it did not create
- where: internal/project/project.go:239 (recoverKilled)
- scenario: With a valid spec and an authored backup at menubar/.perch-build-backup/, run perch build on a volume that supports locks. Recovery recursively deletes the backup based solely on its name, even if perch has never built the project. It should remove only its own staging directories, as the schema promises to leave authored files outside Generated alone.
- evidence: read
- severity: medium
- fix: 
- size: function
- cause: prefix alone identifies staging ownership
- confidence: sure

## Build silently skips non-file artwork paths ending in .png
- where: internal/project/project.go:100 (readIcons)
- scenario: Leave a directory called menubar/Icons/archive.png, or a symlink with that name to a directory, beside a valid referenced icon. perch build succeeds because WithExt excludes resolved directories before readIcons checks them. The schema says that a .png path that is not a file is refused. Referencing archive explicitly does produce an error.
- evidence: read
- severity: low
- fix: internal/files/files.go, internal/project/project_test.go
- size: function
- cause: file enumeration filters out directories before validation
- confidence: sure

## Build accepts artwork names that the bundle volume treats as one
- where: internal/project/project.go:159 (checkDistinct)
- scenario: On a checkout volume that preserves distinct Unicode spellings, export two PNGs named café.png and café.png, with the first accent precomposed and the second combining. Both pass perch build, but installation to APFS fails in writeIcons when the second exclusive create finds the first. The build should catch the normalization collision along with case collisions. The install package already tests this collision on the destination.
- evidence: read
- severity: low
- fix: 
- size: line
- cause: collision key lowercases without normalizing
- confidence: sure

## Recovery can restore an older, partly deleted Generated tree
- where: internal/project/project.go:276 (newestLast)
- scenario: On a volume with build locks but no atomic exchange, a build publishes fresh Generated files, then only partly deletes its old next.last because an old file is locked. Deleting siblings updates that old directory's modification time after the fresh tree was written. If the following build is killed between its two renames, the next recovery can select the partly deleted tree by modification time and discard the intact predecessor. Recovery should restore the tree set aside by the interrupted replacement.
- evidence: read
- severity: low
- fix: internal/project/project_test.go
- size: design
- cause: tree modification time is used as replacement order
- confidence: sure

## Files read

internal/project/project.go

<!-- done: 4 findings, files read: 1 -->

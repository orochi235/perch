## Killed-build cleanup deletes authored directories that share the staging prefix
- where: internal/project/project.go:239 (recoverKilled)
- scenario: Keep build notes in menubar/.perch-build-notes and run perch build on a volume with locks. Recovery treats the directory as abandoned staging and recursively deletes it before writing Generated. The documented build boundary protects authored files outside Generated.
- evidence: read
- severity: low
- size: function
- cause: cleanup identifies staging directories by prefix alone
- confidence: sure

## A validation failure prevents restoration of the last generated tree
- where: internal/project/project.go:217 (Lock)
- scenario: On a volume that supports locks but requires two renames for replacement, kill a build after Generated has moved to next.last. Edit menubar.yaml and introduce a typo in a typed expression, then rerun perch build. The CLI returns the expression error from Emit before calling Lock, so recovery never puts the last generated tree back. The validation error should leave the previous output available.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: recovery is tied to a lock acquired only after validation
- confidence: sure

## Recovery can restore a partially deleted tree in place of the last complete build
- where: internal/project/project.go:276 (newestLast)
- scenario: On a volume that uses two renames, a build publishes its new Generated, then cleanup removes some old files from next.last but fails on a file with an immutable flag. Those deletions advance the old directory's mtime past the published directory's mtime. The next build retries cleanup and still cannot remove that leftover. If it is then killed just after moving Generated aside, the following build chooses the partially deleted tree by mtime and removes the staging directory holding the complete one. Recovery should restore the tree displaced by the interrupted replacement.
- evidence: read
- severity: low
- size: design
- cause: directory modification time doubles as replacement order
- confidence: sure

## A canceled build can acquire the project lock and replace its generated output
- where: internal/project/project.go:211 (Lock)
- scenario: Press Ctrl-C while a build waits for another build to release the lock. If the polling tick and cancellation are both ready when the holder releases the lock, files.Lock can select the tick and succeed. Project.Lock returns success despite the canceled context, and emit replaces Generated before noticing the interrupt. A build canceled while waiting should leave the holder's output in place.
- evidence: read
- severity: low
- size: line
- cause: no cancellation check after lock acquisition
- confidence: sure

## Files read
internal/project/project.go

<!-- done: 4 findings, files read: 1 -->

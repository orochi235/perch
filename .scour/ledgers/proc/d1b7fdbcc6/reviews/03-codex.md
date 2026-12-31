## Canceling a shape sample leaves live descendants that changed process groups
- where: internal/proc/proc.go:48 (Wait)
- scenario: Run `perch shape --from 'bash -c "set -m; sleep 600 & wait"'` and let it time out. Bash job control starts sleep in a separate process group while Bash waits for it. Wait signals only Bash's process group and can return with sleep still alive. The same command as a generated run watch tracks and signals the still-identifiable descendant even though it is in another group.
- evidence: read
- severity: medium
- fix: 
- size: design
- cause: process group membership used as process ancestry
- confidence: sure

## Cancellation can hang waiting for captured output after the tool has died
- where: internal/proc/proc.go:64 (Wait)
- scenario: An install uses a PATH-selected codesign wrapper that starts a detached logging helper inheriting stderr, then waits while the helper stays alive. Ctrl-C kills the wrapper, but toolOutput supplies a bytes.Buffer, so exec.Cmd.Wait also waits for Go's pipe copier. The detached helper keeps that pipe open and survives both group signals. After the two-second grace Wait receives from exited without a bound, so install can hang indefinitely instead of returning the cancellation cause and discarding the staged bundle. Bounding pipe drainage is also necessary when the helper has already been reparented before cancellation.
- evidence: read
- severity: medium
- fix: internal/install/tool.go, internal/install/launchctl.go
- size: function
- cause: unbounded output pipe drainage after cancellation
- confidence: sure

## An expired command deadline can be reported as success
- where: internal/proc/proc.go:41 (Wait)
- scenario: An install's launchctl probe finishes just after its deadline while perch is busy or suspended. If the context notification and the Wait result are both ready when the select runs, Go can choose the result and return nil. The caller accepts an answer past the limit even though launchctl promises errNoAnswer when the limit expires first.
- evidence: read
- severity: low
- fix:
- size: function
- cause: unordered selection between cancellation and completion
- confidence: sure

## Files read

internal/proc/proc.go

<!-- done: 3 findings, files read: 1 -->

## Canceling a shape sample leaves children in other process groups running
- where: internal/proc/proc.go:47 (Wait)
- scenario: Run the documented `perch shape --from` command against a Python helper that starts a worker with `subprocess.Popen(..., start_new_session=True)` and waits for it. Press Ctrl-C while the helper is still waiting. Perch stops the Python helper and returns, but the worker survives. A run watch's timeout stops a child it can still discover through its live parent even when the child is in another process group.
- evidence: read
- severity: medium
- fix: internal/proc/proc.go
- size: design
- cause: cancellation signals only the original process group
- confidence: sure

## A shape sample can succeed after its timeout
- where: internal/proc/proc.go:41 (Wait)
- scenario: A command passed to `perch shape --from` prints valid JSON and exits successfully just after the one-minute deadline. If the waiting goroutine resumes after both the deadline and the exit result are ready, the select can return the successful exit, so perch infers a shape from a sample it should reject. The emitted watcher checks the command's end time against its deadline.
- evidence: read
- severity: low
- fix: internal/proc/proc.go
- size: function
- cause: select arbitrates simultaneous readiness without checking completion against the deadline
- confidence: sure

## Files read

internal/proc/proc.go

<!-- done: 2 findings, files read: 1 -->

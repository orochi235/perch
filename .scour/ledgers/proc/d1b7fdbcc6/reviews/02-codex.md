## Shape cancellation leaves a live child in a separate process group
- where: internal/proc/proc.go:47 (Wait)
- scenario: Run `perch shape --from ./sample-json` with a Python sampler that starts `/bin/sleep 300` using `subprocess.Popen(..., start_new_session=True)` and waits for it before printing JSON. After a minute, Wait signals only the sampler's group. The sampler dies and perch reports a timeout while sleep runs on. The equivalent run watch finds and signals the child while its parent is alive, as promised for shape sampling.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: process-group signaling without descendant tracking
- confidence: sure

## Shape can accept output from a command that exited after its deadline
- where: internal/proc/proc.go:41 (Wait)
- scenario: A JSON sampler prints and exits successfully just after the one-minute deadline. If the waiting goroutine resumes after both the deadline and the successful wait are ready, select can return the exit result and perch can infer a shape. The documented one-minute limit requires a timeout, and the emitted watch checks the process exit time against the deadline.
- evidence: read
- severity: low
- fix: cmd/perch/sample.go
- size: design
- cause: readiness selection without exit-time ordering
- confidence: sure

## Files read

internal/proc/proc.go
<!-- done: 2 findings, files read: 1 -->

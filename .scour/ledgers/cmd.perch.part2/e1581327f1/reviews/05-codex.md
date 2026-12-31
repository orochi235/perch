## A loopback redirect can hide the Local Network warning
- where: cmd/perch/note.go:20 (networkNote)
- scenario: An installed widget's only watch requests `http://localhost:8080/health`, and the local server redirects it to `http://nas.local/health`. The Swift watch uses URLSession's redirect handling and requests the NAS, but install prints no permission guidance because it inspects only the initial host. The watch can fail for lack of Local Network access even though install skipped the note.
- evidence: read
- severity: low
- fix: cmd/perch/note_test.go
- size: line
- cause: initial host used to classify the whole HTTP request
- confidence: sure

## A shape timeout leaves a still-parented helper running if it changed process groups
- where: cmd/perch/sample.go:57 (sample)
- scenario: Sample a Python command that starts a worker with `subprocess.Popen(..., start_new_session=True)` and waits for it. After a minute, `proc.Wait` signals only the original process group. The worker survives even though it was still a child at timeout. The same command as a run watch is stopped with its worker because `Watcher.run` walks the live descendants before signaling.
- evidence: read
- severity: medium
- fix: internal/proc/proc.go
- size: design
- cause: group-only cancellation
- confidence: sure

## A pending hangup can discard the termination signal for the foreground app
- where: cmd/perch/stop.go:45 (catchStops)
- scenario: A foreground app uses `menubar/Sources/` to handle SIGHUP as a reload and leaves the generated SIGTERM shutdown handler in place. A supervisor sends perch HUP and then TERM. If `catchStops` receives both before `runChild` reads the forwarding slot, HUP occupies the slot and TERM is dropped. The app reloads and keeps running, and perch keeps waiting with the temporary bundle still in place. The pending SIGTERM should reach the app so it can shut down.
- evidence: read
- severity: medium
- fix: cmd/perch/stop_test.go
- size: function
- cause: distinct signals share one lossy forwarding slot
- confidence: sure

## Files read

cmd/perch/note.go
cmd/perch/sample.go
cmd/perch/stop.go

<!-- done: 3 findings, files read: 3 -->

## A loopback redirect hides the Local Network permission hint
- where: cmd/perch/note.go:21 (networkNote)
- scenario: A single HTTP watch checks a service at http://localhost:8080/status that redirects to a NAS at http://nas.local/status → the emitted app follows the redirect through URLSession and the watch can fail for lack of Local Network access, while install prints no permission hint because it checks only the initial URL.
- evidence: read
- severity: low
- fix: cmd/perch/note_test.go
- size: function
- cause: only the initial HTTP host is considered
- confidence: sure

## A timed-out shape sample can leave its subprocesses running
- where: cmd/perch/sample.go:57 (sample)
- scenario: A status script starts a worker in its own process group, as a shell script with job control can do, and waits for it → when the sample times out or the user presses Ctrl-C, proc.Wait signals only the script's group, so the worker survives even though its parent was alive when cleanup began. The generated watch discovers and signals descendants in other groups, and the shape guide promises the command and what it started are stopped.
- evidence: read
- severity: medium
- fix: internal/proc/proc.go, cmd/perch/sample_test.go
- size: design
- cause: cleanup follows process group membership only
- confidence: sure

## Ctrl-C during sample output drain leaves background commands running
- where: cmd/perch/sample.go:61 (sample)
- scenario: Run `perch shape --from "sh -c 'sleep 60 & echo {}'"` and interrupt it after the shell exits, while the background sleep still holds the output pipes → proc.Wait has already returned, so the drain loop ignores cancellation, closes the pipes at the end of its grace period, and never signals the surviving process group. The CLI can return 130 while sleep continues running.
- evidence: read
- severity: low
- fix: internal/proc/proc.go, cmd/perch/sample_test.go
- size: function
- cause: cancellation is handled only while waiting for the group leader
- confidence: sure

## A pending signal can suppress a different signal meant for the running app
- where: cmd/perch/stop.go:45 (catchStops)
- scenario: A generated app handles SIGHUP itself to reload, as the runtime permits. A supervisor sends SIGHUP and then SIGTERM to perch in quick succession → if SIGHUP is still in the one-slot forwarding channel, the default case discards SIGTERM. The app reloads and keeps running, and perch remains in runChild waiting for it to exit. SIGTERM needs to reach the app even when SIGHUP is pending. The one-slot signal.Notify channel can also lose the second delivery before forwarding begins.
- evidence: read
- severity: low
- fix: cmd/perch/stop_test.go
- size: function
- cause: distinct stop signals share a lossy one-slot queue
- confidence: sure

## Files read

cmd/perch/note.go
cmd/perch/sample.go
cmd/perch/stop.go

<!-- done: 4 findings, files read: 3 -->

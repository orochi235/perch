## A loopback HTTP watch can need Local Network access after a redirect
- where: cmd/perch/note.go:20 (networkNote)
- scenario: A project has only an HTTP watch on a localhost gateway that redirects its health endpoint to a directly reachable LAN service. The emitted watch uses URLSession's default redirect handling and can fail at the LAN hop, but install suppresses the Local Network guidance because the initial host is localhost. The guidance needs to cover redirects from a loopback URL as well.
- evidence: read
- severity: low
- fix:
- size: function
- cause: classification uses only the initial URL
- confidence: sure

## Shape timeout and cancellation leave descendants in separate process groups running
- where: cmd/perch/sample.go:57 (sample)
- scenario: Run `perch shape --from` on a shell script with job control enabled that starts a long-running worker in the background and waits for it. On Ctrl-C or timeout, proc.Wait signals only the shell's group. The worker has a different group and can keep running after shape returns. The same command as a generated watch reaches the worker through Watcher.Family while its parent is still alive.
- evidence: read
- severity: medium
- fix: internal/proc/proc.go
- size: design
- cause: cancellation tracks a process group without tracking descendants
- confidence: sure

## Shape and run watches repair malformed UTF-8 differently
- where: cmd/perch/sample.go:77 (sample)
- scenario: A command emits JSON with two consecutive invalid UTF-8 bytes, such as two Latin-1 characters, in a property name. Shape's bytes.ToValidUTF8 produces one replacement character for the invalid run, while Watcher.run's Swift UTF-8 decoder produces two. The inferred property therefore differs from the property in the watch's decoded data. Shape should infer from the same repaired text the watch reads.
- evidence: read
- severity: low
- fix:
- size: function
- cause: different replacement rules for adjacent invalid bytes
- confidence: sure

## One terminal Ctrl-C can invoke the foreground app's handler twice
- where: cmd/perch/stop.go:77 (runChild)
- scenario: Run a generated app with `perch run` from an interactive terminal. Its handwritten Swift installs a SIGINT handler to begin a graceful shutdown, with a second interrupt used to end immediately. The terminal delivers Ctrl-C to both the app and perch because they share the foreground process group. Perch then sends the app another SIGINT, so one keypress can skip the graceful shutdown.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: design
- cause: forwarding signals the child already receives from the terminal
- confidence: sure

## A second stop signal can be discarded before it reaches the foreground app
- where: cmd/perch/stop.go:43 (catchStops)
- scenario: A supervisor sends SIGHUP and then SIGTERM to the `perch run` PID in quick succession. The app handles SIGHUP itself and keeps running. If the relay has queued SIGHUP and runChild has not consumed it yet, catchStops drops SIGTERM at its default case. The app and perch can stay up indefinitely after the supervisor has requested termination.
- evidence: read
- severity: low
- fix:
- size: function
- cause: single-slot relay drops pending signals of different kinds
- confidence: sure

## Files read

cmd/perch/note.go
cmd/perch/sample.go
cmd/perch/stop.go

<!-- done: 5 findings, files read: 3 -->

## The install note misses local-network requests reached through loopback redirects
- where: cmd/perch/note.go:20 (networkNote)
- scenario: An HTTP-only spec polls a localhost health endpoint that responds with a 307 redirect to a LAN device. The emitted watch uses URLSession's redirect handling and contacts the device, but the install note is suppressed because the configured URL is loopback. The install should warn that the redirected request can need Local Network access.
- evidence: read
- severity: low
- fix: cmd/perch/note_test.go
- size: function
- cause: permission advice considers only the initial URL
- confidence: sure

## Shape cancellation leaves running descendants that started a new session
- where: cmd/perch/sample.go:57 (sample)
- scenario: A Python sampling command launches a helper with subprocess.Popen(..., start_new_session=True) and waits for it. On Ctrl-C or the one-minute timeout, the sampler signals only the original process group through proc.Wait, leaving the helper running. The equivalent Swift watch discovers descendants before signaling, including those outside the process group while their parent is alive. The documented sampling timeout should stop the helper too.
- evidence: read
- severity: medium
- fix: internal/proc/proc.go, cmd/perch/sample_test.go
- size: design
- cause: process-group-only cancellation
- confidence: sure

## Foreground runs can drop a termination signal behind a pending hangup
- where: cmd/perch/stop.go:45 (catchStops)
- scenario: A generated app uses its own SIGHUP handler to reload and keeps the standard SIGTERM behavior. A supervisor sends SIGHUP and then SIGTERM to the perch PID. If catchStops receives both before runChild consumes the first, its one-slot forwarding channel drops SIGTERM. The app reloads and perch keeps waiting, leaving the temporary bundle and app running after the termination request.
- evidence: read
- severity: low
- fix: cmd/perch/stop_test.go
- size: function
- cause: distinct signals share a lossy one-slot queue
- confidence: sure

## Files read
cmd/perch/note.go
cmd/perch/sample.go
cmd/perch/stop.go

<!-- done: 3 findings, files read: 3 -->

## A loopback HTTP watch can reach the LAN without triggering the install note
- where: cmd/perch/note.go:20 (networkNote)
- scenario: A widget's only watch GETs http://localhost:8080/health and the local service redirects it to http://nas.local/health. Watcher.http uses URLSession's default redirect handling, so the request can fail until Local Network access is granted. Install omits the note because it considers only the first URL's host.
- evidence: read
- severity: low
- size: function
- cause: loopback classification ignores redirects
- confidence: sure

## Shape sampling parses literal braces as action interpolation when finding the executable
- where: cmd/perch/sample.go:82 (start)
- scenario: Run shape with the command line `'{{name=value}}' tool`. The sampler strips the brace-delimited text when looking for an equals sign and tries to execute a file named `{{name=value}}`. With the same argv a run watch sees the equals sign, passes the setting as written, and runs tool.
- evidence: read
- severity: low
- size: function
- cause: command splitter strips template holes from literal argv
- confidence: sure

## Shape cancellation leaves subprocesses that changed process groups running
- where: cmd/perch/sample.go:57 (sample)
- scenario: A sampled shell uses job control to run a helper in a separate process group and waits for it. Ctrl-C or the sample timeout calls proc.Wait, which signals only the original group. The helper can continue running after shape returns. The watch runtime discovers descendants while their parents are alive and signals those in separate groups too.
- evidence: read
- severity: medium
- fix: internal/proc/proc.go
- size: design
- cause: cancellation tracks process groups alone
- confidence: sure

## A stop received during foreground app startup can still launch the app
- where: cmd/perch/stop.go:69 (runChild)
- scenario: Send SIGTERM to perch after runChild's pre-start check but before c.Start has launched the app. The signal goroutine can record cancellation and queue SIGTERM in that interval. runChild still launches the executable and forwards the queued signal only after Start returns. App startup code can run even though perch had already recorded the stop. start and stop handling need a shared ordering so a recorded stop prevents launch.
- evidence: read
- severity: low
- size: function
- cause: separate stop check and child start
- confidence: sure

## Files read

cmd/perch/note.go
cmd/perch/sample.go
cmd/perch/stop.go

<!-- done: 4 findings, files read: 3 -->

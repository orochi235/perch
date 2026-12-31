## Reinstalling after an app rename strands the original bundle
- where: cmd/perch/main.go:329 (runInstall)
- scenario: Install with name Worker, change app.name to Monitor while keeping app.id, and reinstall. Bundle replacement only targets Monitor.app and the plist rewrite discards the reference to Worker.app. Uninstall then removes Monitor.app and the plist but leaves Worker.app in Applications.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: previous bundle path discarded on reinstall
- confidence: sure

## An uninstall can remove the bundle a concurrent install just published
- where: cmd/perch/main.go:350 (runUninstall)
- scenario: Start a reinstall and run uninstall from the same project while compilation is under way. If uninstall removes the bundle just after reinstall publishes it but before the staged plist is renamed, reinstall writes a LaunchAgent pointing to an executable that no longer exists. Both operations need to serialize changes to the installed app and agent.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/project/project.go
- size: design
- cause: no shared lock for the installation lifecycle
- confidence: sure

## The site command can build into a different directory than its output path names
- where: cmd/site/main.go:41 (run)
- scenario: Use -o link/../preview with link pointing to a child of another directory. Preflight checks the path the OS resolves through the link, but publication cleans the same path lexically to preview in the current directory. When both destinations are absent, the build succeeds and prints the requested path, but opening that path finds no site.
- evidence: read
- severity: low
- fix: cmd/site/main.go, internal/site/build.go
- size: function
- cause: inconsistent resolution of the output path
- confidence: sure

## Shape sampling rejects a watch command with leading environment settings
- where: cmd/perch/main.go:481 (runOnce)
- scenario: Use run: [LANG=C, tool, --json] as documented for a watch, then sample it with perch shape --from 'LANG=C tool --json'. The app strips the assignment and runs tool with LANG=C. Shape tries to execute a file named LANG=C, so it cannot sample that watch without moving the setting outside the command or adding a wrapper.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/spec/node/argv.go
- size: function
- cause: sampler skips the watch's environment-prefix handling
- confidence: sure

## Shape sampling keeps unlimited command output in memory
- where: cmd/perch/main.go:487 (runOnce)
- scenario: Sample a verbose status command that writes JSON to stdout and continuously reports progress or retry failures to stderr, such as a status wrapper stuck retrying a disconnected device. The Swift runner drains and drops bytes past 4 MiB per stream. Shape buffers all stderr and stdout, so the command can exhaust the sampler's memory, including when its JSON output is small.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: unbounded subprocess capture buffers
- confidence: sure

## Shape sampling cannot run executable scripts without a shebang that work in watches
- where: cmd/perch/main.go:491 (runOnce)
- scenario: Save a one-line JSON-producing shell script as an executable ./status and use run: [./status]. The Swift watch retries ENOEXEC through /bin/sh and reads the JSON. Running perch shape --from ./status fails with exec format error for the same file.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: missing ENOEXEC fallback in the sampler
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go
cmd/perch/note.go
cmd/perch/stop.go
cmd/site/main.go

<!-- done: 6 findings, files read: 7 -->

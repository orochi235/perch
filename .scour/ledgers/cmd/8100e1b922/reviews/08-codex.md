## Shape passes shell line continuations as literal newlines
- where: cmd/perch/argv.go:20 (splitArgv)
- scenario: Paste a multiline command into a quoted `--from` value with a backslash immediately before the newline, as in a shell recipe. The splitter puts the newline into argv outside quotes and keeps both characters inside double quotes. Shell quoting removes the pair in both contexts, as the command guide promises.
- evidence: read
- severity: low
- fix: cmd/perch/argv.go
- size: function
- cause: escaped newline treated as an argument character
- confidence: sure

## Init overwrites an existing editor schema before creating the starter
- where: cmd/perch/init.go:77 (runInit)
- scenario: A repo already has a customized menubar.schema.json and no menubar.yaml, for example after removing the spec during a rewrite. Running init silently replaces the existing schema. It can also replace it on an invocation that loses the race to create menubar.yaml.
- evidence: read
- severity: medium
- fix: cmd/perch/init.go
- size: function
- cause: unconditional schema write before exclusive spec creation
- confidence: sure

## Init rejects a legal name containing a line break
- where: cmd/perch/init.go:71 (runInit)
- scenario: Run init in a directory whose name contains a newline, followed by an ordinary word such as Backup. The name can be a quoted YAML scalar and is permitted by app.name, but the first interpolation puts the word on an uncommented line, so the starter fails to parse.
- evidence: read
- severity: low
- fix: cmd/perch/init.go
- size: line
- cause: raw name interpolated into a YAML comment
- confidence: sure

## A stop sent directly to perch during Swift compilation waits for swiftc
- where: cmd/perch/bundle.go:47 (bundleApp)
- scenario: A task runner sends SIGTERM to the perch process while swiftc is compiling. perch queues the signal and checks it only after the blocking compiler call returns. The compiler keeps running and the staging directory persists until it exits, indefinitely if the toolchain stalls.
- evidence: read
- severity: medium
- fix: cmd/perch/stop.go, internal/install/bundle.go
- size: design
- cause: signal polling after synchronous subprocess completion
- confidence: sure

## Foreground run leaves watch subprocesses behind on Ctrl-C
- where: cmd/perch/stop.go:61 (runChild)
- scenario: Interrupt perch run while a run watch is executing a long command. The Swift runtime uses POSIX_SPAWN_SETPGROUP to put the watch in a new process group. Terminal Ctrl-C and perch's forwarded signal reach the app but miss that group. Once the app dies, its timeout loop is also gone, leaving the watch running past teardown.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/runtime/Runtime.swift, cmd/perch/stop.go
- size: design
- cause: abrupt app termination without coordinated subprocess cleanup
- confidence: sure

## Run with -C resolves relative watch paths from the caller's directory
- where: cmd/perch/main.go:64 (env.run)
- scenario: From a parent directory, run perch run -C widget for a spec whose exists watch checks a marker file beside menubar.yaml. The child inherits the parent's cwd, so the Swift fileExists call checks the wrong directory and the preview can disagree with perch run started inside widget.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: project directory not passed to the foreground executable
- confidence: sure

## Install can publish a replacement bundle before finding that its plist cannot be installed
- where: cmd/perch/main.go:286 (runInstall)
- scenario: A directory occupies the target .plist path, for example after an incorrect backup or folder restore. StageAgent successfully writes a sibling file since it only checks the mode of regular destinations. Install then replaces the bundle before the file-over-directory rename fails, leaving an unsuccessful install with the bundle already changed.
- evidence: read
- severity: medium
- fix: internal/install/agent.go, cmd/perch/main.go
- size: design
- cause: bundle publication precedes guaranteed agent publication
- confidence: sure

## Interrupting install during agent reload can leave the app stopped
- where: cmd/perch/main.go:292 (runInstall)
- scenario: Press Ctrl-C after the loading message while Reload is waiting for launchd to release the old label. Signals have already been restored to their default behavior. perch dies after bootout and before bootstrap, so a previously running widget stays stopped despite the new bundle and plist being in place.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/install/launchctl.go
- size: function
- cause: signal protection ends before the bootout and bootstrap sequence
- confidence: sure

## Uninstall recursively deletes a directory at the expected plist path
- where: cmd/perch/main.go:336 (runUninstall)
- scenario: A directory occupies the expected .plist filename and launchd reports the label is unloaded. Uninstall applies RemoveAll to the path and erases its contents. Only a LaunchAgent plist should be removed there, with an unexpected directory left in place.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: recursive bundle removal reused for the plist
- confidence: sure

## Shape can hang after the sampling command has exited
- where: cmd/perch/main.go:404 (runOnce)
- scenario: A sampling script emits its JSON and exits after starting a long-lived background helper that inherits stdout or stderr. Go's Output waits for the pipe readers to see EOF. With no WaitDelay the shape command stays blocked until the helper closes those streams, even though the sampling process finished.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: subprocess output pipes have no post-exit wait bound
- confidence: sure

## Site prints an unusable URL when asked to bind an available port
- where: cmd/site/main.go:49 (run)
- scenario: Invoke the documentation preview with -serve localhost:0 to avoid a port collision. The kernel selects a real port, but the CLI advertises http://localhost:0 and never reports the actual listener address. The same announcement runs before binding, so a failed bind also briefly claims the site is serving.
- evidence: read
- severity: low
- fix: cmd/site/main.go
- size: function
- cause: status reported from the requested address before listening
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go
cmd/perch/note.go
cmd/perch/stop.go
cmd/site/main.go

<!-- done: 11 findings, files read: 7 -->

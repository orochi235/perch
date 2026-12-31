## Shape changes shell line continuations into argument bytes
- where: cmd/perch/argv.go:20 (splitArgv)
- scenario: Paste a shell command containing a backslash followed by a physical newline into --from, such as a multiline jq invocation. Shell quoting removes the pair outside single quotes. Perch appends a newline when unquoted and appends both bytes when double-quoted, so the command can fail or sample different data.
- evidence: read
- severity: low
- fix: cmd/perch/argv.go
- size: function
- cause: missing line-continuation handling
- confidence: sure

## Init places a raw multiline name into the YAML comment
- where: cmd/perch/init.go:71 (runInit)
- scenario: Run init in a directory named with a newline, such as a directory whose name is the two lines My and Widget. The name satisfies the app-name restrictions, but the second line escapes the comment and the starter fails parsing. The generated comment should keep every line commented or use a single-line representation of the name.
- evidence: read
- severity: low
- fix: cmd/perch/init.go
- size: line
- cause: raw interpolation into a line comment
- confidence: sure

## Install can replace the app before discovering the plist cannot be published
- where: cmd/perch/main.go:286 (runInstall)
- scenario: A directory exists at the LaunchAgent plist path, for example after moving a backup directory there by mistake. StageAgent successfully writes a sibling temporary file because its destination check only covers regular files. bundleApp publishes the replacement, then renaming the staged file over the directory fails. The install should fail with the existing app intact.
- evidence: read
- severity: medium
- fix: internal/install/agent.go
- size: function
- cause: staging misses destination type conflicts
- confidence: sure

## Uninstall recursively deletes a directory at the LaunchAgent plist path
- where: cmd/perch/main.go:336 (runUninstall)
- scenario: A previous configuration or manual move left a directory with files at the expected .plist path. Once launchd reports the label absent, RemoveAll deletes that directory and every file inside it. Uninstall should refuse the unexpected directory.
- evidence: read
- severity: high
- fix: cmd/perch/main.go
- size: function
- cause: recursive removal of a file destination
- confidence: sure

## Shape resolves relative PATH entries from the caller's directory despite -C
- where: cmd/perch/main.go:401 (runOnce)
- scenario: With PATH=bin:/usr/bin:/bin and a data sampler in the target project's bin, perch shape -C target --from sampler can fail lookup or pick the caller's sampler. exec.Command searches before c.Dir is assigned, and Go also refuses implicit execution through a relative PATH match. The documented working-directory behavior should apply to the command lookup as well.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: function
- cause: executable lookup precedes working-directory selection
- confidence: sure

## A stop during Dock icon generation or signing can still publish the new installed app
- where: cmd/perch/bundle.go:48 (bundleApp)
- scenario: Press Ctrl-C or send SIGTERM after swiftc finishes while install is preparing the Dock icon or signing. If those subprocesses complete, BuildBundle publishes because the only stop check inside it precedes that work. runInstall then publishes the plist and returns the signal status without reloading. A stop before publication should leave the old install in place.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go, cmd/perch/bundle.go
- size: function
- cause: cancellation checkpoint precedes final staging work
- confidence: sure

## Init follows an editor-schema symlink and overwrites its target
- where: cmd/perch/init.go:77 (runInit)
- scenario: A project shares an editor schema with another directory using a menubar.schema.json symlink. Init truncates the shared target. If that symlink points to the not-yet-created menubar.yaml, init creates the spec path with JSON Schema content and then refuses to write the starter because the spec path now exists. Init should handle the schema path without writing through the link.
- evidence: read
- severity: medium
- fix: cmd/perch/init.go
- size: function
- cause: direct write through the schema path
- confidence: sure

## Foreground apps resolve relative watch paths from the caller's directory despite -C
- where: cmd/perch/main.go:64 (env.run)
- scenario: A project uses an exists watch on status.json beside its spec. Running perch run in the project sees the file, but perch run -C project from its parent makes the Swift process check the parent's status.json. The documented -C working directory should also apply to the foreground process.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: child inherits the caller's working directory
- confidence: sure

## A signal sent to perch during compilation does not stop the compiler
- where: cmd/perch/bundle.go:47 (bundleApp)
- scenario: A supervisor sends SIGTERM to the perch run PID while swiftc is compiling. catchStops intercepts it, but the synchronous compiler call must return before perch notices. A lengthy or stuck compilation holds both perch and its staging files after the stop request. The compile path should act on the signal while the compiler is running.
- evidence: read
- severity: medium
- fix: cmd/perch/bundle.go, internal/install/bundle.go, cmd/perch/stop.go
- size: design
- cause: cancellation checked only after a blocking compiler call
- confidence: sure

## The site command prints port zero when the listener receives an ephemeral port
- where: cmd/site/main.go:49 (run)
- scenario: Run the site command with -serve 127.0.0.1:0 to avoid conflicts with another local server. It prints http://127.0.0.1:0, but the kernel assigns a different port and the command never reports it. The serving URL should use the bound port.
- evidence: read
- severity: low
- fix: cmd/site/main.go
- size: function
- cause: reports requested address before binding
- confidence: sure

## Files read

cmd/perch/argv.go
cmd/perch/bundle.go
cmd/perch/init.go
cmd/perch/main.go
cmd/perch/note.go
cmd/perch/stop.go
cmd/site/main.go

<!-- done: 10 findings, files read: 7 -->

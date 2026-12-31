## Shape preserves backslash-newline instead of continuing the command line
- where: cmd/perch/argv.go:20 (splitArgv)
- scenario: Paste a command with a shell-style backslash-newline continuation into a single quoted --from value. The newline becomes an argument character outside quotes, and both the backslash and newline survive inside double quotes. Both forms should remove the pair under the command guide's shell quoting rule.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: newline treated as a literal escape target
- confidence: sure

## Init can corrupt a pre-existing editor schema before refusing to create the starter
- where: cmd/perch/init.go:77 (runInit)
- scenario: Run init in a directory where menubar.yaml is a dangling symlink and menubar.schema.json is an existing project file. Stat reports no spec, the schema is overwritten, and writeNew then rejects the occupied spec path. Detect the occupied path before replacing the schema.
- evidence: read
- severity: medium
- fix: —
- size: line
- cause: existence check follows the final symlink
- confidence: sure

## Init puts a multiline app name into an unescaped YAML comment
- where: cmd/perch/init.go:71 (runInit)
- scenario: Pass -name with a literal newline, such as a directory basename containing a line break. The schema permits that path component, but the line after the newline appears outside the starter comment and can make the generated YAML fail parsing.
- evidence: read
- severity: low
- fix: —
- size: line
- cause: raw interpolation into a line comment
- confidence: sure

## Install replaces the app before discovering a directory at the plist destination
- where: cmd/perch/main.go:286 (runInstall)
- scenario: Replace the installed plist with a directory of the same name, then rebuild. StageAgent skips its replacement check for a directory and successfully stages a file alongside it. The CLI publishes the app, then fails to rename the plist over the directory. The install should fail before replacing the app when its plist cannot be published.
- evidence: read
- severity: medium
- fix: internal/install/agent.go
- size: function
- cause: preflight only checks regular files
- confidence: sure

## Changing app.name before uninstall leaves the installed bundle behind
- where: cmd/perch/main.go:315 (runUninstall)
- scenario: Install an app named OldName, edit app.name to NewName while retaining app.id, then uninstall. The CLI unloads the label and removes its plist but derives NewName.app from the edited spec. Removing that nonexistent path succeeds, so the CLI claims the uninstall completed and leaves OldName.app behind. The installed plist identifies the old executable before it is removed.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: installed bundle location reconstructed from mutable source
- confidence: sure

## Shape resolves bare command names against the caller's directory before applying -C
- where: cmd/perch/main.go:401 (runOnce)
- scenario: A repo has bin/sample on a relative PATH entry bin. Running perch shape -C repo --from sample from its parent should find the repo's sampler just as changing into repo first would. exec.Command performs PATH lookup in the parent before Cmd.Dir is set, so it can report command not found even though repo/bin/sample exists.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: executable lookup precedes the child directory selection
- confidence: sure

## Shape can wait for an unrelated background process after its sampler exits
- where: cmd/perch/main.go:404 (runOnce)
- scenario: Use --from with a sampler script that starts a long-running helper in the background and then prints JSON and exits. If the helper inherits stdout or stderr, exec.Cmd.Output waits for the copy goroutine on that stream until the helper closes it. Shape should finish once the sampler has exited and its output has been collected.
- evidence: read
- severity: medium
- fix: —
- size: function
- cause: unbounded pipe drain on process exit
- confidence: sure

## A signal sent to perch during compilation does not stop the compiler
- where: cmd/perch/bundle.go:46 (bundleApp)
- scenario: From another terminal, send SIGTERM to the perch PID during a slow Swift compile. The CLI catches the signal, but the synchronous SwiftC call waits for swiftc to finish before checking the channel. A stuck compiler makes the command ignore the stop indefinitely and keeps its staged files around.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, cmd/perch/stop.go, internal/install/bundle.go
- size: design
- cause: cancellation checked only after the compiler returns
- confidence: sure

## Run can start the app after perch has already received a stop
- where: cmd/perch/stop.go:53 (runChild)
- scenario: Send SIGTERM to the CLI after runRun checks caught and before the foreground child starts. runChild starts the app unconditionally, then sees the queued signal and forwards it. The app can begin executing even though the requested stop preceded launch.
- evidence: read
- severity: low
- fix: —
- size: line
- cause: pending stop checked only after child startup
- confidence: sure

## Site prints an unusable address when the OS chooses the serving port
- where: cmd/site/main.go:49 (run)
- scenario: Run site with -serve 127.0.0.1:0 to avoid a port collision. The server listens on an OS-selected port, but the reported URL still contains port 0. Report the address from the bound listener after binding succeeds.
- evidence: read
- severity: low
- fix: —
- size: function
- cause: configured address printed before binding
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

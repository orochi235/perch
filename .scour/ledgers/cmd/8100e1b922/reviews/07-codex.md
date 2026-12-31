## Init overwrites an existing editor schema
- where: cmd/perch/init.go:77 (runInit)
- scenario: Generate menubar.schema.json with perch schema, customize it, then run perch init before creating menubar.yaml → init truncates the existing schema without warning. It should preserve the existing file or refuse before writing.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: unconditional schema write
- confidence: sure

## Init rejects valid app names containing a newline
- where: cmd/perch/init.go:71 (runInit)
- scenario: Pass an app name consisting of two lines, Widget and Preview, with -name, or run init in a directory named that way → the second line of the name escapes the starter's comment and YAML parsing fails, although the documented app.name rule allows that path component and the actual name field is quoted.
- evidence: read
- severity: low
- fix:
- size: line
- cause: raw name interpolated into a single-line comment
- confidence: sure

## Shape preserves shell line continuations as argument data
- where: cmd/perch/argv.go:20 (splitArgv)
- scenario: Paste a multiline --from command with a backslash immediately before a newline, outside quotes or inside double quotes → the newline is added to the argument, with the backslash also retained inside double quotes. The command guide promises shell quoting and backslash behavior, under which the pair disappears and a continuation between words creates no argument.
- evidence: read
- severity: low
- fix:
- size: function
- cause: no escaped-newline handling
- confidence: sure

## Shape and schema resolve symlink parent paths differently from a command in the selected directory
- where: cmd/perch/main.go:180 (under)
- scenario: In widget, let linked point at ../shared/versions. Run perch shape -C widget --sample linked/../sample.json → filepath.Join collapses linked/.. and reads widget/sample.json. Opening that relative path from inside widget reads shared/sample.json. Schema can likewise overwrite widget/schema.json when asked to write linked/../schema.json.
- evidence: read
- severity: low
- fix:
- size: line
- cause: lexical path cleaning before symlink resolution
- confidence: sure

## Foreground runs inherit the caller's directory instead of the selected project
- where: cmd/perch/main.go:64 (env.run)
- scenario: Run perch run -C widget from its parent with an exists watch for a relative file in widget → the executable inherits the parent working directory, and the runtime tests the file there. Invoking perch run inside widget gives the opposite result for the same spec.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: project directory omitted from child launch
- confidence: sure

## Install replaces the app before discovering that the plist cannot be published
- where: cmd/perch/main.go:286 (runInstall)
- scenario: A directory already occupies ~/Library/LaunchAgents/<id>.plist, such as one left by a failed manual setup → StageAgent succeeds because it can write beside the directory, bundleApp publishes the replacement, and renaming the staged regular file onto the directory fails. The failed install should leave the previous app standing as the staging comment promises.
- evidence: read
- severity: medium
- fix: internal/install/agent.go
- size: function
- cause: staging checks the parent without ensuring the destination can be replaced
- confidence: sure

## Install can leave a job stopped if interrupted during reload
- where: cmd/perch/main.go:292 (runInstall)
- scenario: Press Ctrl-C after launchctl boots out the previous agent and while Reload polls for the label to clear → perch has restored default signal handling, so it exits before bootstrapping the replacement and leaves the menu bar app stopped. Interrupting after publication should leave a completed reload or restore the prior running state.
- evidence: read
- severity: medium
- fix: internal/install/launchctl.go
- size: function
- cause: cancellation protection ends before the launchd transition
- confidence: sure

## A stop after Swift compilation can still publish a replacement app
- where: cmd/perch/bundle.go:48 (bundleApp)
- scenario: Send SIGTERM to perch during icon rendering or signing after swiftc returns → the signal is queued, BuildBundle publishes the replacement, and runInstall sees the signal only after it commits the plist as well. A stop while the bundle is still being prepared should preserve the previous install.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go
- size: function
- cause: cancellation check before resource generation and signing
- confidence: sure

## A stop queued before child startup can still launch the app
- where: cmd/perch/stop.go:53 (runChild)
- scenario: Ctrl-C arrives after runRun's final caught check and before the foreground executable starts → runChild starts it and only then consumes the pending signal, so the app can begin initialization or polling despite cancellation. A stop already pending at the child handoff should abort startup.
- evidence: read
- severity: low
- fix:
- size: function
- cause: child startup precedes pending-signal check
- confidence: sure

## Site announces a listening URL before binding and prints the wrong port for port zero
- where: cmd/site/main.go:49 (run)
- scenario: Build with -serve localhost:0 → the listener gets a real ephemeral port but stdout prints http://localhost:0. With an occupied fixed port, stdout claims the site is being served before binding fails. The startup line should follow a successful bind and use the bound port.
- evidence: read
- severity: low
- fix:
- size: function
- cause: serving status uses the requested address before binding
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

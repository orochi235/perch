## Shape and schema reject the documented project directory flag
- where: cmd/perch/main.go:309 (runShape), cmd/perch/main.go:368 (runSchema)
- scenario: From a parent directory, run `perch shape -C widget --sample sample.json` or `perch schema -C widget -o menubar.schema.json` → both exit with an unknown flag, although README says every command accepts `-C`.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: two commands bypass the shared directory flag
- confidence: sure

## A stray positional argument silently discards later flags
- where: cmd/perch/main.go:124 (parse)
- scenario: Run `perch build widget -C widget` from another valid project → Go's flag parser stops at `widget` and the CLI rebuilds the current project's Generated directory. The unused positional operand should produce a usage error before touching either project.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: positional arguments left unchecked
- confidence: sure

## Ctrl-C leaves the foreground run bundle on disk
- where: cmd/perch/main.go:193 (runRun)
- scenario: Run the documented foreground dev loop and stop it with the advertised Ctrl-C → terminal SIGINT also terminates the Go parent, so its deferred RemoveAll never deletes the compiled temporary bundle. Repeated runs accumulate bundles.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: temporary bundle cleanup depends on normal return
- confidence: sure

## Shape cannot sample a command with a space in a single argument
- where: cmd/perch/main.go:322 (runShape)
- scenario: Run `perch shape --from 'cat "My Sample.json"'` → cat gets two arguments containing literal quotes instead of one filename. The advertised argv input needs a way to preserve argument boundaries without using a shell.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: whitespace splitting loses argv boundaries
- confidence: sure

## Init leaves an unretryable starter when writing the schema fails
- where: cmd/perch/init.go:75 (runInit)
- scenario: A project has no menubar.yaml and has a directory at menubar.schema.json → init writes menubar.yaml and fails on the schema. After removing the obstruction, retry fails because init's own starter already exists.
- evidence: read
- severity: medium
- fix: cmd/perch/init.go
- size: function
- cause: two-file initialization has no rollback
- confidence: sure

## Uninstall deletes a bundle even when unloading its agent fails
- where: cmd/perch/main.go:289 (runUninstall)
- scenario: Run uninstall while launchctl cannot be started, for example from an IDE task whose PATH omits it → the CLI reports the label was not loaded, deletes its plist and executable, then reports success while launchd still holds the agent. A failed bootout should block removal unless the agent is confirmed absent.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/install/launchctl.go
- size: design
- cause: all bootout errors treated as absence
- confidence: sure

## Uninstall can delete a different app that shares the configured name
- where: cmd/perch/main.go:281 (runUninstall)
- scenario: Two projects use app.name Dashboard with different IDs. Install the first, then run uninstall in the second before ever installing it → the second label is absent and uninstall removes the first project's Dashboard.app. Verify the bundle belongs to the requested ID before removal.
- evidence: read
- severity: high
- fix: cmd/perch/main.go, internal/install/bundle.go
- size: design
- cause: bundle path checked without verifying bundle identity
- confidence: sure

## Installing a second app with the same name overwrites the first app's bundle
- where: cmd/perch/main.go:240 (runInstall)
- scenario: Install two projects named Dashboard with distinct IDs → BuildBundle removes the first Dashboard.app and substitutes the second. The first agent's plist still points at that executable path, so a later launch of the first job starts the second app. Reject the bundle collision before replacing it.
- evidence: read
- severity: high
- fix: cmd/perch/main.go, internal/install/bundle.go
- size: design
- cause: bundle replacement keyed only by display name
- confidence: sure

## Install replaces the working bundle before discovering it cannot write the agent plist
- where: cmd/perch/main.go:240 (runInstall)
- scenario: Reinstall a running app whose plist has become read-only → the bundle is replaced, writing the plist fails, and the old job remains loaded. With no rollback, the installed bundle and running version diverge despite the failed install.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go, internal/install/bundle.go
- size: design
- cause: bundle committed before agent update
- confidence: sure

## Install claims a failed HTTP watch stays successful
- where: cmd/perch/main.go:263 (runInstall)
- scenario: Install a spec with an HTTP watch against a local host and deny Local Network access → the printed message says that the command exits zero and .ok stays true. The HTTP watch has no command and its runtime sets .ok only on a 2xx response, so a denied request leaves it false.
- evidence: read
- severity: low
- fix: cmd/perch/main.go
- size: line
- cause: one command-specific explanation used for all watches
- confidence: sure

## Init can overwrite a spec created between its existence check and write
- where: cmd/perch/init.go:75 (runInit)
- scenario: Two init commands for a new project use different -name values and both pass Stat before either writes → both can succeed and the second truncates the first's new spec despite the already-exists guard. Use exclusive creation so one fails before overwriting.
- evidence: read
- severity: medium
- fix: cmd/perch/init.go
- size: function
- cause: existence check and creation are separate operations
- confidence: sure

## Site accepts an output path containing the source tree and recursively removes it
- where: cmd/site/main.go:20 (main)
- scenario: Run the site builder with `-o "$PWD"` from the repo root → the command accepts the repo as the build destination and internal/site's write stage calls RemoveAll on it before writing HTML. Reject an output path equal to or containing the source tree before rendering.
- evidence: read
- severity: high
- fix: internal/site/build.go, cmd/site/main.go
- size: function
- cause: destructive output replacement without source containment check
- confidence: sure

## Files read

cmd/perch/init.go
cmd/perch/main.go
cmd/site/main.go

<!-- done: 12 findings, files read: 3 -->

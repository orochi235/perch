## A directory at the LaunchAgent plist path passes staging and breaks the install after bundle replacement
- where: internal/install/agent.go:20 (StageAgent)
- scenario: After an install, move the plist aside and leave a directory at its former path, for example while restoring a backup. The next install stages successfully because the existing target is a directory. runInstall publishes the new app and discards the previous one before its rename of the staged regular file onto the directory fails. Staging should reject this destination while the installed app is still intact.
- evidence: read
- severity: medium
- size: function
- cause: destination type is unchecked before staging
- confidence: sure

## Concurrent installs can overwrite another app despite the bundle ownership check
- where: internal/install/bundle.go:76 (BuildBundle)
- scenario: Start installs from two projects with the same app.name and distinct app.id values while the destination is absent. Both pass CheckOwner before Swift compilation. If the first publishes before the second reaches publish, the second renames the first app aside and deletes it, leaving the first project's agent pointed at the other project's executable. The conflicting install should refuse the occupied destination.
- evidence: read
- severity: medium
- size: design
- cause: ownership check is separated from publication without serialization
- confidence: sure

## A cleanup error leaves the new bundle installed without publishing its staged LaunchAgent plist
- where: internal/install/bundle.go:146 (publish)
- scenario: Reinstall over a bundle whose old Contents subtree contains a locked file. Moving the bundle root aside and publishing its replacement can succeed while deleting the locked descendant fails. publish returns an error and runInstall discards the staged plist, so a change to the install PATH is lost and the old job is left loaded against the replacement bundle. The install should either keep the old pair or complete the new pair and surface the leftover backup separately.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: design
- cause: post-publication cleanup failure is treated as a failed publication
- confidence: likely

## Relative PATH entries containing a symlink followed by parent traversal resolve differently after install
- where: internal/install/plist.go:133 (InstallPATH)
- scenario: Run perch from a project root with PATH beginning `toolchain/../bin:`, where `toolchain` is a symlink to `/opt/team/releases/current`, and a watch invokes a bare tool from `/opt/team/releases/bin`. The foreground app inherits the original PATH and filesystem traversal follows the symlink before processing `..`. filepath.Abs lexically cleans the entry into the project's own bin directory for the LaunchAgent, so the installed watch runs a different tool or cannot find it.
- evidence: read
- severity: low
- size: function
- cause: lexical normalization changes symlink traversal
- confidence: sure

## A carriage return in the app name changes the executable path decoded from both plists
- where: internal/install/plist.go:141 (escape)
- scenario: A YAML double-quoted name containing an escaped carriage return, such as `"Build\rMonitor"`, passes the app-name path-component rules. The compiler writes the executable with the original name, but XML normalizes literal carriage returns to line feeds, so CFBundleExecutable and the LaunchAgent program path decode to a different name. The plist must preserve the filename or the build must reject the name explicitly.
- evidence: read
- severity: low
- size: line
- cause: XML escaping omits carriage-return preservation
- confidence: sure

## Files read

internal/install/agent.go
internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/owner.go
internal/install/plist.go

<!-- done: 5 findings, files read: 6 -->

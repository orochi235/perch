## Globbing the project path can stage artwork from a different checkout
- where: internal/install/bundle.go:124 (copyIcons)
- scenario: Install from checkout `Dashboard [2]` beside an older checkout `Dashboard 2` with generated Swift and its own `menubar/Icons/logo.png`. The literal asset check succeeds in `Dashboard [2]`, but both the Swift source glob and the installer resource glob resolve to `Dashboard 2`. The bundle ships the sibling's artwork, or lacks `logo.png` if the sibling has no artwork. The project directory should be used literally in both places.
- evidence: read
- severity: medium
- fix: internal/project/project.go
- size: function
- cause: literal directory interpolated into glob pattern
- confidence: sure

## A second widget with the same app name overwrites the first widget's executable
- where: internal/install/bundle.go:108 (BuildBundle)
- scenario: Install two projects both named `Dashboard`, with distinct valid IDs. Both resolve to `~/Applications/Dashboard.app`; after the second install, the first agent remains registered and its ProgramArguments still point to the shared executable path. At the next login both labels try to run the second widget. The installer should detect the ownership conflict before replacing the bundle.
- evidence: read
- severity: high
- fix:
- size: function
- cause: destination removed without checking bundle identity
- confidence: sure

## An interrupted replacement can leave an installed agent without an executable
- where: internal/install/bundle.go:108 (BuildBundle)
- scenario: Interrupt a reinstall after the old bundle has been removed and before the staged rename completes. The existing LaunchAgent still points at the bundle path, but that path has no executable. Replacing a complete staged bundle should keep a usable bundle at the target across the commit step.
- evidence: read
- severity: medium
- fix:
- size: design
- cause: delete and rename are separate operations
- confidence: sure

## Reinstall stops a running agent that was disabled for future logins
- where: internal/install/launchctl.go:39 (Reload)
- scenario: Turn off Start at Login for a running perch widget using another widget's documented launchagent toggle. Reinstall the running widget. Reload boots it out, then directly bootstraps its still-disabled label, which launchd refuses. Reinstall should restart the running copy while preserving the login setting, as the emitted Restart action does.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: bootstrap ignores persistent launchd disable override
- confidence: sure

## Reload can time out after the label has already been released
- where: internal/install/launchctl.go:41 (Reload)
- scenario: During reinstall the old process finishes shutting down during the last 50 ms sleep. Every print up to that sleep returned success, but the label is free when the sleep ends. Reload reports that launchd still holds the label and leaves the replacement stopped. It should inspect the label after the last wait before deciding.
- evidence: read
- severity: low
- fix:
- size: function
- cause: final sleep has no following check
- confidence: sure

## Shell-relative PATH entries are copied into a different working directory
- where: internal/install/plist.go:118 (InstallPATH)
- scenario: From the repo root, use `PATH=./bin:$PATH` with a watch running a bare helper supplied by the repo's `bin` directory. The foreground app inherits the shell's working directory, so the runtime's PATH lookup works. The installed agent has no WorkingDirectory and inherits the copied relative entry, so it cannot resolve the same helper.
- evidence: read
- severity: medium
- fix: cmd/perch/main.go
- size: function
- cause: PATH snapshot omits working-directory context
- confidence: sure

## XML plist strings can corrupt the installed executable path
- where: internal/install/plist.go:125 (escape)
- scenario: Set a double-quoted YAML app name to `"Dashboard\rDev"`. The name validator accepts it and the executable is staged with the carriage return in its filename, but the literal carriage return in the XML plist is normalized to a line feed by XML parsing. The bundle metadata and agent path should identify the file as staged, or the build should reject an unsupported name. XML-forbidden characters such as a YAML-escaped vertical tab can instead make the plist malformed.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go
- size: function
- cause: markup escaping alone does not round-trip XML text
- confidence: sure

## Files read

internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/plist.go

<!-- done: 7 findings, files read: 4 -->

## A LaunchAgent symlink to a FIFO can hang install and uninstall
- where: internal/install/agent.go:51 (CheckAgent)
- scenario: A stale LaunchAgent symlink now points at a named pipe instead of its former plist. CheckAgent permits the symlink and starts plutil on its target without a deadline. Reading the target can block waiting for a writer, and AgentBundle also opens through the symlink directly. Reject nonregular targets or handle the link itself without opening a pipe.
- evidence: read
- severity: low
- fix: internal/install/owner.go
- size: function
- cause: the file-type check covers the link but the reads follow it
- confidence: likely

## Installing can overwrite an unreadable LaunchAgent with a different label
- where: internal/install/agent.go:51 (CheckAgent)
- scenario: On a case-insensitive volume, a valid dev.example.Worker.plist has read access removed while its directory remains writable. Installing dev.example.worker reaches the same path. CheckAgent ignores the permission error as it would a damaged plist, and publication can rename over the file because it does not require file read permission. The original label and plist should be preserved when ownership cannot be checked.
- evidence: read
- severity: low
- fix: internal/install/owner.go
- size: function
- cause: ownership checks conflate unreadable and malformed plists
- confidence: sure

## A valid path containing a carriage return changes in both plists
- where: internal/install/plist.go:135 (escape)
- scenario: Set app.name to "Build\rStatus" using a YAML escape. The name passes CheckAppName and names the executable on disk. Literal carriage returns in the XML normalize to line feeds, so CFBundleExecutable and ProgramArguments name a different file. The plist should round-trip the executable name, or the spec should reject it before emission.
- evidence: read
- severity: low
- fix:
- size: line
- cause: XML escaping omits carriage-return normalization
- confidence: sure

## A permitted app name can produce XML that a plist reader rejects
- where: internal/install/plist.go:135 (escape)
- scenario: Set app.name to "Build\u0007Status" using a YAML escape. CheckAppName allows the non-NUL control character, and the bundle writer includes it literally in Info.plist. XML 1.0 cannot represent it, so the build can emit Swift for a spec whose bundle metadata cannot be read. Reject the name when validating the spec or serialize it in a plist format that supports the character.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go
- size: function
- cause: accepted names exceed the XML character repertoire
- confidence: sure

## Force-killed installs leave staged files that future installs never collect
- where: internal/install/bundle.go:145 (StageBundle)
- scenario: Force-quit perch while swiftc is compiling an install. StageAgent has already written a temporary plist in LaunchAgents, and StageBundle has created a .perch-build- directory next to the app. Neither cleanup runs after SIGKILL. Subsequent installs create new temporary paths and leave the abandoned paths behind, so repeated interruptions accumulate files.
- evidence: read
- severity: low
- fix: internal/install/agent.go, cmd/perch/main.go
- size: design
- cause: staging cleanup depends entirely on the original process
- confidence: sure

## A failed status lookup can discard a running widget before reinstall fails
- where: internal/install/launchctl.go:55 (Reload)
- scenario: Reinstall a loaded widget whose label is disabled at login. Bootout succeeds, then print-disabled fails transiently. bootstrap treats that error as a reason to try the ordinary bootstrap, which launchd refuses for the disabled label. The widget that was running is now stopped. Determine the login setting before unloading the running widget so a failed lookup can leave it running.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: a prerequisite for restarting a disabled label is checked after bootout
- confidence: sure

## Files read

internal/install/agent.go
internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/owner.go
internal/install/plist.go
internal/install/tool.go

<!-- done: 6 findings, files read: 7 -->

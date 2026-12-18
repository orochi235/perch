## Repository paths containing brackets can silently drop icon assets
- where: internal/install/bundle.go:124 (copyIcons)
- scenario: Install with `-C 'Tools [local]'` while a sibling `Tools l` checkout has already generated Swift. The earlier source glob finds the sibling Swift, so compilation can proceed. The asset check sees the intended checkout's PNG, but the bundle glob reads the sibling's Icons directory and silently copies its artwork or nothing.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go
- size: function
- cause: literal directory interpolated into a glob pattern
- confidence: sure

## Installing two apps with the same name overwrites the first app
- where: internal/install/bundle.go:108 (BuildBundle)
- scenario: Install two specs named `Monitor` with different IDs. Their agents have distinct labels, but both point into `~/Applications/Monitor.app`. The second install deletes the first bundle, so the first agent starts the second binary on its next launch. An existing bundle belonging to another ID should be protected from replacement.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go
- size: function
- cause: replacement ignores the identity of the destination bundle
- confidence: sure

## Bundle replacement can discard the previous app if publication fails
- where: internal/install/bundle.go:108 (BuildBundle)
- scenario: Two installs for the same destination overlap. One removes the working bundle, then the other publishes its staged bundle before the first renames. The first rename now fails because the destination is a nonempty directory, and that install has already discarded the previous app. A replacement should publish atomically against the existing bundle or preserve it on failure.
- evidence: read
- severity: medium
- fix: internal/install/bundle.go
- size: design
- cause: separate destructive removal and publication
- confidence: sure

## Reinstalling an agent disabled at login stops it and fails to restart it
- where: internal/install/launchctl.go:39 (Reload)
- scenario: Disable the app's own LaunchAgent at login through a documented LaunchAgent toggle while leaving it running, then reinstall. Reload boots it out and calls bootstrap with the disabled override still set. Launchd refuses that bootstrap, leaving the newly installed app stopped. The runtime Start and Restart paths already handle this case by temporarily enabling the job and restoring the login preference.
- evidence: read
- severity: medium
- fix: internal/install/launchctl.go
- size: function
- cause: bootstrap ignores the disabled override
- confidence: sure

## Reload can time out even though launchd releases the label within the wait
- where: internal/install/launchctl.go:41 (Reload)
- scenario: During a reinstall launchd still holds the label on the fortieth check but releases it during the final 50 ms sleep. Reload returns a claim that launchd still holds it without checking again, leaving the app stopped even though bootstrap can now succeed.
- evidence: read
- severity: low
- fix: internal/install/launchctl.go
- size: function
- cause: last sleep follows the last observation
- confidence: sure

## Reload treats a failed launchctl probe as proof the label is gone
- where: internal/install/launchctl.go:38 (Reload)
- scenario: During a reload the launchctl print subprocess is interrupted while the outgoing job is still being torn down. CLI.Print returns an error for the interrupted subprocess just as it would for an absent job. Reload immediately attempts bootstrap into the release gap and can fail, although another successful probe could have let it finish.
- evidence: read
- severity: low
- fix: internal/install/launchctl.go
- size: function
- cause: probe failures share the absent-service result
- confidence: sure

## Project-local PATH entries stop resolving after installation
- where: internal/install/plist.go:119 (InstallPATH)
- scenario: From a project root, prepend `./bin` to PATH and use a bare helper name in a run watch. The foreground app's runtime uses /usr/bin/env and resolves the helper against that working directory. The installed agent receives the same relative PATH entry but has no working directory set to the project, so the same watch fails to find the helper.
- evidence: read
- severity: medium
- fix: internal/install/plist.go
- size: function
- cause: relative PATH entries serialized without their base directory
- confidence: sure

## A carriage return in the app name changes its executable path in both plists
- where: internal/install/plist.go:125 (escape)
- scenario: A YAML name such as `"Monitor\rLocal"` passes the name check and becomes the actual executable filename. Both plist writers emit a literal carriage return, which XML normalizes to a line feed. The decoded executable or program path no longer matches the file. The emitted plist must preserve the name or build validation must reject it.
- evidence: read
- severity: low
- fix: internal/install/plist.go
- size: line
- cause: XML line-end normalization is unaccounted for
- confidence: sure

## Files read

internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/plist.go

<!-- done: 8 findings, files read: 4 -->

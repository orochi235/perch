## Installing a second app with the same name replaces the first app's executable
- where: internal/install/bundle.go:108 (BuildBundle)
- scenario: Install two specs with app.name set to Dashboard and different app.id values. Both resolve to ~/Applications/Dashboard.app, and the second install deletes and replaces the first bundle. The first launch agent's separate plist still points to that executable path, so at the next login both labels launch the second app. Reject a bundle destination owned by another ID before replacing it.
- evidence: read
- severity: medium
- size: function
- cause: unconditional replacement without checking bundle identity
- confidence: sure

## A failed bundle replacement can leave the existing app missing
- where: internal/install/bundle.go:108 (BuildBundle)
- scenario: Interrupt perch install after RemoveAll starts deleting the current bundle and before Rename publishes the staged bundle. The existing LaunchAgent still points to the old path, but a subsequent launch has a missing or incomplete app even though the new bundle was already compiled and signed. Replacement should preserve a complete bundle at the installed path throughout.
- evidence: read
- severity: medium
- size: function
- cause: removal and publication are separate operations
- confidence: sure

## Unreadable artwork directories silently produce bundles without artwork
- where: internal/install/bundle.go:124 (copyIcons)
- scenario: Leave menubar/Icons searchable but unreadable for the installing user, with readable logo.png inside and app.icon set to {asset: logo}. Project.checkIcons can stat the known file, but filepath.Glob ignores the directory read error, returning no matches. Install succeeds without logo.png and the generated app cannot draw the asset. Report the read error so installation stops.
- evidence: read
- severity: low
- size: function
- cause: glob suppresses directory I/O errors
- confidence: sure

## Reinstalling a widget disabled at login stops it and fails to bring it back
- where: internal/install/launchctl.go:34 (Reload)
- scenario: Install a widget, then use perch's documented Start at Login toggle from another widget to disable the first widget's label while it is still running. Reinstall the first widget. Reload boots it out, then calls Bootstrap directly, which launchd refuses for a disabled label. The documented Start and Restart actions handle the same state by enabling temporarily, starting the job, and restoring its disabled preference.
- evidence: read
- severity: medium
- size: design
- cause: install reload ignores persistent launchd disable state
- confidence: sure

## Reload mistakes launchctl query failures for an absent service
- where: internal/install/launchctl.go:38 (Reload)
- scenario: Run perch install over SSH on a Mac without an active GUI login for that user. The print command fails because the GUI domain is unavailable. Reload treats the failure as evidence that the service is gone and proceeds to bootstrap. A failed probe should be reported with the original launchctl diagnostic and should only permit bootstrap when it confirms the service is absent.
- evidence: read
- severity: low
- size: design
- cause: service absence and query failure share one error path
- confidence: sure

## An installed widget loses project-local commands from a relative PATH
- where: internal/install/plist.go:118 (InstallPATH)
- scenario: From a project root, prepend ./bin to PATH and configure a watch with run: [project-status] where project-status lives in that directory. Perch run inherits the shell's working directory and the watch finds it through /usr/bin/env. Install copies the relative PATH verbatim into a launch agent with no WorkingDirectory, so the same watch cannot find the command when launched by launchd.
- evidence: read
- severity: low
- size: function
- cause: relative PATH entries carried across working directories
- confidence: sure

## A valid YAML app name can produce a malformed plist or a different executable name
- where: internal/install/plist.go:125 (escape)
- scenario: Use the double-quoted YAML app name "Status\t\ePanel". The name check accepts it as one path component and the compiler receives that filename, but escape emits the raw ESC byte in Info.plist and the agent plist, which XML 1.0 forbids. A raw carriage return in a name is also normalized to a line feed by XML, so even a parseable plist can point to a different executable. Validate characters XML cannot represent during the build and preserve representable carriage returns when serializing paths.
- evidence: read
- severity: low
- fix: internal/spec/node/name.go
- size: function
- cause: XML serializer only escapes markup characters
- confidence: sure

## Files read

internal/install/bundle.go
internal/install/icns.go
internal/install/launchctl.go
internal/install/plist.go

<!-- done: 7 findings, files read: 4 -->

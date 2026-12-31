## A directory with an asset suffix aborts bundling
- where: internal/files/files.go:29 (WithExt)
- scenario: A project keeps a valid selected icon and a directory named archive.png under menubar/Icons, for example after unpacking an asset archive into a folder with that name. Project validation accepts the selected icon, but copyIcons attempts to read the directory and perch install fails. Bundling should copy the PNG files and skip directories. The same suffix-only check can pass a directory named Helpers.swift to swiftc.
- evidence: read
- severity: low
- fix: internal/files/files.go
- size: function
- cause: suffix matching without checking entry type
- confidence: sure

## A broken ancestor link is treated as a missing templates directory
- where: internal/files/outside.go:14 (Outside)
- scenario: A project uses the shipped service template and its menubar link points at a moved directory. The lookup of menubar/templates returns ENOENT during Lstat, so Outside reports success and the template resolver falls back to its shipped source. The resolver should report the dangling link, as it already does when templates itself is the dangling link. The normal build catches the bad menubar link later when publishing, but project.Load accepts it.
- evidence: read
- severity: low
- fix: internal/files/outside.go
- size: function
- cause: ENOENT from an ancestor is indistinguishable from a missing leaf in the early return
- confidence: sure

## A spelling that differs only in case can reject an in-project template link
- where: internal/files/outside.go:23 (Outside)
- scenario: On a case-insensitive macOS volume, run perch with -C pointing to /Users/me/PerchWidget while a local template symlink points to /Users/me/perchwidget/shared.yaml in the same directory. Both spellings open the same checkout, but EvalSymlinks preserves the case of ordinary path components and Rel compares them case-sensitively. The template is rejected as outside even though it resolves to a file in the checkout.
- evidence: read
- severity: low
- fix: internal/files/outside.go
- size: function
- cause: lexical containment check on paths whose filesystem identity matches
- confidence: sure

## Files read

internal/files/files.go
internal/files/outside.go

<!-- done: 3 findings, files read: 2 -->

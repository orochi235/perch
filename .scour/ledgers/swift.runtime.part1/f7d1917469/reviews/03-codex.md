## A redirect after a successful POST's 303 can fail the action
- where: internal/backend/swiftappkit/runtime/Actions.swift:96 (PostRedirects.urlSession)
- scenario: A POST succeeds and returns 303 to a receipt URL. The receipt responds with 307 to its canonical URL, which would return 200. URLSession proposes a GET for the second redirect because the 303 already switched methods. The delegate blocks that 307 and the action reports that following it would drop the POST. The POST already arrived, and the schema says to follow 307.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: redirect decision checks the proposed method without considering the current method
- confidence: sure

## A templated open action can resolve to a different filesystem target
- where: internal/backend/swiftappkit/runtime/Actions.swift:37 (Act.open)
- scenario: A menu item uses `open: "{{picker.out}}"` for a command that prints the selected path or nothing when there is no selection. The template passes the build check and an empty result reaches the file URL initializer as a relative path, resolving to the current directory. The app can open that directory and report success even though the action supplied no target. The runtime also omits the parser's NUL check, so an interpolated filesystem path containing a NUL can be read only up to that character instead of being rejected.
- evidence: read
- severity: medium
- fix:
- size: line
- cause: resolved target bypasses path validation
- confidence: likely

## An interpolated Cancel button can terminate the app
- where: internal/backend/swiftappkit/runtime/Actions.swift:318 (Quit.should)
- scenario: A quit choice uses `text: "{{label.out}}"` to display a label from a watch. The watch returns `Cancel`, so the first and default button appears as Cancel alongside the implicit Cancel button. Choosing the first one, or pressing Return, quits and can run its configured action. The schema reserves Cancel for dismissing the prompt. A watch that returns an empty string similarly bypasses the prohibition on blank choices.
- evidence: read
- severity: medium
- fix:
- size: function
- cause: quit prompt trusts interpolated button labels
- confidence: sure

## A whitespace-only multiline status badge survives in the preview
- where: internal/backend/swiftappkit/runtime/Preview.swift:83 (encoded)
- scenario: A status badge reads a run watch that emits whitespace across multiple lines, such as `" \n "`, and the docs sample supplies the same output. The live status button normalizes it to an empty badge and draws only the icon. The preview encodes the raw nonempty string, so the site's bar renderer creates a badge span beside the icon and lays out space for it.
- evidence: read
- severity: low
- fix:
- size: line
- cause: preview skips status badge normalization
- confidence: sure

## Files read

internal/backend/swiftappkit/runtime/Actions.swift
internal/backend/swiftappkit/runtime/Preview.swift

<!-- done: 4 findings, files read: 2 -->

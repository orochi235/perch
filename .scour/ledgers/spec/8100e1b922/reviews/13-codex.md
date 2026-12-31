## A quit button can interpolate to Cancel and still quit the app
- where: internal/spec/validate.go:243 (validateQuit)
- scenario: Set a quit button's text to "{{labels.out}}" and have its run watch return Cancel. Build accepts the template, and the runtime adds both the interpolated Cancel and the implicit Cancel. Clicking the first terminates the app. A watch with empty output similarly produces an unlabeled quit choice. The quit schema prohibits both rendered labels.
- evidence: read
- severity: medium
- fix: internal/backend/swiftappkit/render/quit.go, internal/backend/swiftappkit/runtime/Actions.swift
- size: function
- cause: label validation runs before interpolation
- confidence: sure

## Run action validation can reject a valid interpolated absolute executable
- where: internal/spec/validate.go:145 (validateAction)
- scenario: A watch supplies the absolute path prefix /opt/tools/release. A menu action with run: ['{{tool.out}}=arm64'] should launch the executable at /opt/tools/release=arm64, since an argument beginning with / is the command even when it contains =. CheckArgv erases the hole and checks =arm64, so the build instead reports that the action only sets variables. The inverse also passes validation: run: ['{{"LANG=C"}}'] lowers to a sole environment assignment and Watcher.run reports that there is no command only when clicked.
- evidence: read
- severity: medium
- fix: internal/spec/node/argv.go, internal/backend/swiftappkit/render/menu.go
- size: function
- cause: deleting holes changes how argv is classified
- confidence: sure

## CEL holes in window titles bypass build checking and display literally
- where: internal/spec/window.go:67 (parseWindow)
- scenario: Set window.title to "Dashboard · {{health.out}}" using the output of a run watch. The expression section of docs/schema.md applies CEL to holes outside watches. The build emits the title through SwiftString, and WebWindow assigns it verbatim, so the title shows {{health.out}}. Misspelling the watch as {{heath.out}} also passes build. The title needs expression lowering or an explicit schema exception with build-time rejection of holes.
- evidence: read
- severity: low
- fix: internal/backend/swiftappkit/window.go, docs/schema.md, internal/schema/schema.go
- size: design
- cause: window title is parsed and emitted as a static string
- confidence: sure

## The window parser rejects a zoom range the schemas accept
- where: internal/spec/window.go:175 (validate)
- scenario: Set window.zoom to {min: 1, max: 1, step: 0.1}. The reference says min is at most 1 and max at least 1, and the editor schema accepts both bounds. Build rejects the range because min must be strictly below max. The runtime clamp would keep the page at actual size. The reference and editor should expose the strict range requirement if the parser intends to refuse a fixed zoom.
- evidence: read
- severity: low
- fix: docs/schema.md, internal/schema/schema.go
- size: line
- cause: the strict range requirement is present only in validation
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 4 findings, files read: 5 -->

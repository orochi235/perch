## Post URL checking rejects a hole that supplies two hex digits
- where: internal/spec/validate.go:148 (checkPostURL)
- scenario: A POST target written as "https://example.com/files/%{{'20'}}" would lower to a valid URL with a percent-encoded space. The checker substitutes one digit, producing an incomplete escape at the end of the path, then tries parsing the braces verbatim and rejects the spec before the backend can lower it.
- evidence: read
- severity: low
- size: function
- cause: one placeholder used for every URL component
- confidence: sure

## YAML boolean aliases silently change the app gutter
- where: internal/spec/spec.go:69 (rawApp)
- scenario: Setting app.gutter to the unquoted word off uses yaml.v3's legacy boolean conversion for typed bool fields and disables the checkmark column. The schema accepts a boolean, so this value should be rejected. The backend receives NoGutter and drops the column, and a toggle in the menu may instead fail with a misleading gutter error.
- evidence: read
- severity: low
- size: line
- cause: implicit YAML boolean coercion
- confidence: sure

## An explicitly empty window title is replaced with the app name
- where: internal/spec/window.go:72 (parseWindow)
- scenario: A dashboard with title: "" asks for an empty window caption. The parser assigns app.name and the Swift backend emits that title, even though the schema accepts an empty string and omission is how the app-name default is selected.
- evidence: read
- severity: low
- size: line
- cause: empty value conflated with omission
- confidence: sure

## A blank zoom block silently disables the controls
- where: internal/spec/window.go:40 (rawWindow)
- scenario: An author leaves zoom: in the window block while adding the controls. The typed pointer decodes YAML null to nil and the generated View menu omits the zoom controls. The schema requires a mapping with min, max and step when zoom is written.
- evidence: read
- severity: low
- size: function
- cause: null mapping conflated with omission
- confidence: sure

## An out-of-range port passes build validation for window and POST targets
- where: internal/spec/window.go:107 (Window.validate)
- scenario: A dashboard configured with http://localhost:70000/ passes the URL check because net/url parses the numeric port without checking its range. The generated WebKit window cannot connect to that port. A literal POST target at the same address also passes checkPostURL and fails only when clicked. Both are invalid static targets that the build could reject.
- evidence: read
- severity: medium
- fix: internal/spec/node/url.go
- size: function
- cause: URL validation checks port syntax but omits range
- confidence: sure

## Files read

internal/spec/icons.go
internal/spec/spec.go
internal/spec/types.go
internal/spec/validate.go
internal/spec/window.go

<!-- done: 5 findings, files read: 5 -->

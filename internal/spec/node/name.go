package node

import (
	"fmt"
	"regexp"
	"strings"
)

// Identifier is what a watch name or a shape field has to be: expressions
// select it and the backend declares it, and neither survives a hyphen.
var Identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// CELReserved are words CEL's own grammar refuses as identifiers. Rejecting
// them here names the watch; letting one through only fails later, quoting an
// expression the author did not write.
var CELReserved = map[string]bool{
	"as": true, "break": true, "const": true, "continue": true, "else": true,
	"false": true, "for": true, "function": true, "if": true, "import": true,
	"in": true, "let": true, "loop": true, "namespace": true, "null": true,
	"package": true, "return": true, "true": true, "var": true, "void": true,
	"while": true,
}

// swiftMemberReserved are the words Swift refuses after a dot. self is too:
// CheckBound refuses it as a name, and validateType as a shape field.
var swiftMemberReserved = map[string]bool{"init": true, "Type": true, "Protocol": true}

func CheckName(kind, path, name string) error {
	switch {
	case name == "":
		return fmt.Errorf("%s: a %s name cannot be empty", path, kind)
	case strings.Trim(name, "_") == "":
		return fmt.Errorf("%s: %s is not a usable %s name; it needs a letter or a digit", path, name, kind)
	case !Identifier.MatchString(name):
		return fmt.Errorf("%s: %q is not a usable %s name; expressions select it by name, so it must be letters, digits and underscores, starting with a letter or underscore", path, name, kind)
	case CELReserved[name]:
		return fmt.Errorf("%s: %q is reserved in CEL, so no expression could name it", path, name)
	case swiftMemberReserved[name]:
		return fmt.Errorf("%s: %q is a name Swift reserves even after a dot, so the emitted app could not reach it", path, name)
	}
	return nil
}

// CheckTemplateName keeps a template name to one file in menubar/templates.
func CheckTemplateName(path, name string) error {
	if !Identifier.MatchString(name) {
		return fmt.Errorf("%s: %q is not a template name; a template is named by its file in menubar/templates, so it is letters, digits and underscores", path, name)
	}
	return nil
}

// CheckParamName keeps a parameter name to what ${name} can select.
func CheckParamName(path, name string) error {
	if !Identifier.MatchString(name) {
		return fmt.Errorf("%s: %q is not a parameter name; a template fills it in as ${name}, so it is letters, digits and underscores", path, name)
	}
	return nil
}

// CheckOutletName keeps an outlet name to one a template's menu: or status: can
// key. Nothing selects it in an expression, so CEL's reserved words are fine.
func CheckOutletName(path, name string) error {
	if !Identifier.MatchString(name) {
		return fmt.Errorf("%s: %q is not an outlet name; it is letters, digits and underscores, starting with a letter or underscore", path, name)
	}
	return nil
}

// CheckBound refuses the names perch binds itself: it inside an each:, self
// inside a template, and query in a field: item's action.
func CheckBound(path, name, kind string) error {
	binder := map[string]string{
		"it":    "each: binds its element to it",
		"self":  "a template binds its own use to self",
		"query": "a field: item binds its typed text to query",
	}[name]
	if binder == "" {
		return nil
	}
	return fmt.Errorf("%s: %q is bound by perch itself (%s), so a %s cannot take that name", path, name, binder, kind)
}

// bundleID is what launchd will take as a label and what install will use as a
// plist filename.
var bundleID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// CheckAppName keeps app.name a single path component. install joins it onto
// ~/Applications and uninstall calls RemoveAll on the result, so a name that
// walks out of that directory deletes somewhere else entirely.
func CheckAppName(name string) error {
	switch {
	case strings.Contains(name, "/"):
		return fmt.Errorf("app.name: %q cannot contain a path separator; it names a bundle in ~/Applications", name)
	case strings.ContainsRune(name, 0):
		return fmt.Errorf("app.name: %q holds a NUL character, which no file name can", name)
	case name == "." || name == "..":
		return fmt.Errorf("app.name: %q is not a name", name)
	case strings.HasPrefix(name, "."):
		return fmt.Errorf("app.name: %q cannot start with a dot", name)
	}
	return nil
}

// CheckPath refuses a path, or a URL opened as one is, that names nothing: the
// system reads either only up to its first NUL.
func CheckPath(path, value string) error {
	return checkPath(path, value, asWritten(value))
}

// CheckPathHoles is CheckPath for one that may have {{ }} holes, some of them
// known at build. One known to come out blank is refused too, as one written so.
func CheckPathHoles(path, value string) error {
	parts := templateParts(value)
	if isBlankText(parts) {
		return fmt.Errorf("%s: %q comes out empty, so a click would do nothing", path, value)
	}
	return checkPath(path, value, parts)
}

func checkPath(path, value string, parts []part) error {
	if textHas(parts, "\x00") {
		return fmt.Errorf("%s: %q holds a NUL character, which no path or URL can", path, value)
	}
	return nil
}

func CheckAppID(id string) error {
	if !bundleID.MatchString(id) {
		return fmt.Errorf("app.id: %q is not a bundle identifier; launchd takes it as a label and install as a plist filename, so it must be letters, digits, dots, dashes and underscores, e.g. dev.example.menubar", id)
	}
	return nil
}

// CheckLabel is what launchd will take as a service label. It is the same
// grammar app.id follows, checked separately because the two name different
// things: one is the widget, the other is what the widget watches.
func CheckLabel(path, label string) error {
	if !bundleID.MatchString(label) {
		return fmt.Errorf("%s.launchagent: %q is not a launchd label; a label is letters, digits, dots, dashes and underscores, e.g. dev.example.worker", path, label)
	}
	return nil
}

func WithArticle(word string) string {
	if word != "" && strings.ContainsRune("aeiou", rune(word[0])) {
		return "an " + word
	}
	return "a " + word
}

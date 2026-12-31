package swift

import (
	"fmt"
	"strings"

	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
)

// Names assigns every object in every declared shape a Swift struct name
// that is unique across the emitted file and starts with madePrefix. Deriving a name from the field path
// alone is not enough: a field a_b and a field b nested under a both read as
// PerchFleetDataAB, and the second declaration is what the compiler complains about.
type Names struct {
	shape  map[*spec.Type]string
	result map[string]string // Watch.Key() -> its result struct
	use    map[string]string // use name -> its struct
	alias  map[string]string // a type perch does not name -> its alias here
}

// fixedTypes are the types emitted code names in an expression, by names perch
// does not choose.
var fixedTypes = []string{"String", "Int", "Double", "Bool", "JSONValue"}

// madePrefix starts every type made from a watch or a use. menubar/Sources/ is
// compiled in the same module and perch never reads it, so a plain name could
// redeclare one of its types, or hide one it imports: a watch named dispatch
// would make a DispatchData.
const madePrefix = "Perch"

func NameStructs(s *spec.Spec) Names {
	n := Names{shape: map[*spec.Type]string{}, result: map[string]string{}, use: map[string]string{}, alias: map[string]string{}}
	// Each declared name becomes a property, and inside its struct it hides a
	// type of the same name from every expression.
	declared := declaredNames(s)
	// A type a swift: action names is the author's, in the same module.
	taken := ActionTypes(s)
	for name := range declared {
		taken[name] = true
	}
	for _, t := range fixedTypes {
		if declared[t] {
			n.alias[t] = unique(madePrefix+"Plain"+t, taken)
		}
	}
	for _, u := range s.Uses {
		n.use[u.Name] = unique(madePrefix+typeStem(u.Name)+"Use", taken)
	}
	// Result names are claimed before shapes, so a shape never takes one out
	// from under the watch it belongs to. Watch names differ but Exported() can
	// flatten two of them together: a_b and aB both read as AB.
	for _, w := range s.AllWatches() {
		n.result[w.Key()] = unique(madePrefix+watchStem(w)+"Result", taken)
	}
	for _, w := range s.AllWatches() {
		n.assign(w.Shape, madePrefix+watchStem(w)+"Data", taken)
	}
	return n
}

// ActionTypes is every type the app's swift: actions name: the part of each
// before the dot, which the author declares in menubar/Sources/.
func ActionTypes(s *spec.Spec) map[string]bool {
	types := map[string]bool{}
	add := func(a spec.Action) {
		if a.Kind == spec.ActionSwift {
			name, _, _ := strings.Cut(a.Swift, ".")
			types[name] = true
		}
	}
	var items func([]spec.Item)
	items = func(list []spec.Item) {
		for _, it := range list {
			add(it.Action)
			items(it.Menu)
		}
	}
	items(s.Menu)
	for _, r := range s.App.Quit {
		for _, b := range r.Buttons {
			add(b.Action)
		}
	}
	return types
}

// declaredNames is every name of the author's that becomes a property.
func declaredNames(s *spec.Spec) map[string]bool {
	names := map[string]bool{}
	var fields func(t *spec.Type)
	fields = func(t *spec.Type) {
		if t == nil {
			return
		}
		fields(t.Elem)
		for _, f := range t.Fields {
			names[f.Name] = true
			fields(f.Type)
		}
	}
	for _, w := range s.AllWatches() {
		names[w.Name] = true
		fields(w.Shape)
	}
	for _, u := range s.Uses {
		names[u.Name] = true
		for _, st := range u.States {
			names[st.Name] = true
		}
	}
	return names
}

// fixed is how emitted code spells one of fixedTypes.
func (n Names) fixed(name string) string {
	if alias, ok := n.alias[name]; ok {
		return alias
	}
	return name
}

// Unhide starts a body inside a struct of the author's names, where a lowered
// expression names fixedTypes as they are: it aliases back any that are hidden.
func (n Names) Unhide(b *Buf) {
	for _, t := range fixedTypes {
		if alias, ok := n.alias[t]; ok {
			b.Line("typealias %s = %s", t, alias)
		}
	}
}

// typeStem is what a declared name's type names start with: Exported, behind
// the name's own leading underscores. Dropping those would leave _24h starting
// with a digit, which no Swift type can.
func typeStem(name string) string {
	return name[:len(name)-len(strings.TrimLeft(name, "_"))] + Exported(name)
}

func watchStem(w spec.Watch) string {
	if w.Scope == "" {
		return typeStem(w.Name)
	}
	return typeStem(w.Scope) + Exported(w.Name)
}

func unique(base string, taken map[string]bool) string {
	name := base
	for i := 2; taken[name]; i++ {
		name = fmt.Sprintf("%s%d", base, i)
	}
	taken[name] = true
	return name
}

// assign walks in the order emitObjects writes, so a suffixed name lands on the
// same struct every build.
func (n Names) assign(t *spec.Type, base string, taken map[string]bool) {
	if t == nil {
		return
	}
	switch t.Kind {
	case spec.TypeList:
		n.assign(t.Elem, base, taken)
	case spec.TypeObject:
		name := unique(base, taken)
		n.shape[t] = name
		for _, f := range t.Fields {
			n.assign(f.Type, name+Exported(f.Name), taken)
		}
	}
}

// swiftType names the Swift type a declared shape lowers to.
func (n Names) swiftType(t *spec.Type) string {
	switch t.Kind {
	case spec.TypeString:
		return n.fixed("String")
	case spec.TypeInt:
		return n.fixed("Int")
	case spec.TypeDouble:
		return n.fixed("Double")
	case spec.TypeBool:
		return n.fixed("Bool")
	case spec.TypeList:
		return "[" + n.swiftType(t.Elem) + "]"
	case spec.TypeObject:
		return n.shape[t]
	}
	return n.fixed("JSONValue")
}

func (n Names) swiftZero(t *spec.Type) string {
	switch t.Kind {
	case spec.TypeString:
		return `""`
	case spec.TypeInt, spec.TypeDouble:
		return "0"
	case spec.TypeBool:
		return "false"
	case spec.TypeList:
		return "[]"
	case spec.TypeObject:
		return n.shape[t] + "()"
	}
	return n.fixed("JSONValue") + ".null"
}

// EmitShapes writes one Decodable struct per object in every declared shape. The
// module is shared with menubar/Sources/, where a type may have the name of any
// protocol of Swift's, so each is written with its module, as in the runtime.
// Each field falls back to its zero value, so a command that prints a partial
// document still opens a menu.
func EmitShapes(s *spec.Spec, n Names) string {
	b := &Buf{}
	for _, t := range fixedTypes {
		if alias, ok := n.alias[t]; ok {
			b.Line("typealias %s = %s", alias, t)
		}
	}
	if len(n.alias) > 0 {
		b.Line("")
	}
	for _, w := range s.AllWatches() {
		if w.Shape != nil {
			emitObjects(b, w.Shape, n)
		}
	}
	if b.String() == "" {
		return ""
	}
	return Header + "\nimport Foundation\n\n" + b.String()
}

// emitObjects writes t's struct and every struct nested inside it, deepest last.
func emitObjects(b *Buf, t *spec.Type, n Names) {
	switch t.Kind {
	case spec.TypeList:
		emitObjects(b, t.Elem, n)
		return
	case spec.TypeObject:
	default:
		return
	}

	b.Line("struct %s: Swift.Decodable, Swift.Equatable, Blank {", n.shape[t])
	b.In()
	for _, f := range t.Fields {
		b.Line("var %s: %s = %s", Decl(f.Name), n.swiftType(f.Type), n.swiftZero(f.Type))
	}
	if len(t.Fields) > 0 {
		b.Line("")
	}
	b.Line("init() {}")
	b.Line("")
	b.Line("static func == (a: %s, b: %s) -> %s {", n.shape[t], n.shape[t], n.fixed("Bool"))
	b.In()
	// The == Swift would write compares a string field by String's own.
	for _, f := range t.Fields {
		b.Line("guard %s.same(a.%s, b.%s) else { return false }", n.swiftType(f.Type), Decl(f.Name), Decl(f.Name))
	}
	b.Line("return true")
	b.Out()
	b.Line("}")
	b.Line("")
	// Swift refuses a raw type on an enum with no cases. The container is still
	// asked for, since that is what refuses a value that is not an object.
	if len(t.Fields) == 0 {
		b.Line("private enum CodingKeys: Swift.CodingKey {}")
		b.Line("")
		b.Line("init(from decoder: Swift.Decoder) throws {")
		b.In()
		b.Line("_ = try decoder.container(keyedBy: CodingKeys.self)")
		b.Out()
		b.Line("}")
		b.Out()
		b.Line("}")
		b.Line("")
		return
	}
	keys := keysName(t)
	b.Line("private enum %s: String, Swift.CodingKey {", keys)
	b.In()
	// The cases are perch's names, not the fields': the enum has members of its
	// own, and a field named rawValue or hashValue would clash with one.
	for i, f := range t.Fields {
		b.Line("case key%d = %s", i, celswift.SwiftString(f.Name))
	}
	b.Out()
	b.Line("}")
	b.Line("")
	b.Line("init(from decoder: Swift.Decoder) throws {")
	b.In()
	b.Line("let c = try decoder.container(keyedBy: %s.self)", keys)
	for i, f := range t.Fields {
		// Qualified with self. because a field named self binds to the instance
		// otherwise, backticks and all, and the assignment stops compiling.
		b.Line("self.%s = (try? c.decode(%s.self, forKey: .key%d)) ?? %s",
			Decl(f.Name), n.swiftType(f.Type), i, n.swiftZero(f.Type))
	}
	b.Out()
	b.Line("}")
	b.Out()
	b.Line("}")
	b.Line("")

	for _, f := range t.Fields {
		emitObjects(b, f.Type, n)
	}
}

// keysName is the struct's CodingKey enum, named so no field of the struct
// shadows it: a field named CodingKeys makes CodingKeys.self ambiguous.
func keysName(t *spec.Type) string {
	taken := map[string]bool{}
	for _, f := range t.Fields {
		taken[f.Name] = true
	}
	return unique("CodingKeys", taken)
}

// resultTypeName is the struct holding one watch's poll outcome.
func (n Names) ResultType(w spec.Watch) string { return n.result[w.Key()] }

// useTypeName is the struct holding one use's watches and states.
func (n Names) UseType(u spec.Use) string { return n.use[u.Name] }

// ResultPath is where a watch's result lives in Results: its own property, or
// one inside its use's.
func ResultPath(w spec.Watch) string {
	if w.Scope == "" {
		return Decl(w.Name)
	}
	return Decl(w.Scope) + "." + Decl(w.Name)
}

func (n Names) DataTypeAndZero(w spec.Watch) (string, string, bool) {
	if !w.JSON {
		return "", "", false
	}
	if w.Shape == nil {
		return "JSONValue", "JSONValue.null", true
	}
	return n.swiftType(w.Shape), n.swiftZero(w.Shape), true
}

package render

import (
	"fmt"
	"strings"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/celswift"
	"github.com/orochi235/perch/v2/internal/spec"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// menuGen hands out unique local names so nested submenus and each: loops do
// not shadow one another.
type menuGen struct {
	b *swift.Buf
	n int
	// written counts the submenus, fields and items that act, which each take a
	// number that says at run time which item a row was drawn from.
	written int
	// rows is the label of each each: row around the item being written, in Swift.
	rows   []string
	spec   *spec.Spec
	file   *celswift.Env
	scopes map[string]*celswift.Env
	// preview empties swift: actions, whose methods a preview is built without.
	preview bool
	hooks   []hook
}

// hook is one method a swift: action names. It is written as a constant outside
// the functions, whose own names (menu, results, sub1) would hide a type of the
// author's with the same one.
type hook struct {
	name   string
	target string // Type.method, as menubar.yaml spells it
	query  bool   // a field's, which hands it the text
}

// hook is the constant holding target, made once per kind of call.
func (g *menuGen) hook(target string, query bool) string {
	for _, h := range g.hooks {
		if h.target == target && h.query == query {
			return h.name
		}
	}
	types := swift.ActionTypes(g.spec)
	name := fmt.Sprintf("hook%d", len(g.hooks)+1)
	for types[name] {
		name += "_"
	}
	g.hooks = append(g.hooks, hook{name: name, target: target, query: query})
	return name
}

// writeHooks writes each as a closure holding a call, the way the author would
// write one: a reference to the method would drop its default arguments. Actions
// run on the main thread, and saying so lets the method be a @MainActor one,
// which a nonisolated closure may not call. A type in menubar/Sources/ may be
// named MainActor too, so Swift's own is spelled in full.
func (g *menuGen) writeHooks() {
	if len(g.hooks) > 0 {
		g.b.Line("")
	}
	for _, h := range g.hooks {
		typ, method, _ := strings.Cut(h.target, ".")
		target := swift.Decl(typ) + "." + swift.Decl(method)
		if h.query {
			text := "text"
			if typ == text {
				text += "_"
			}
			g.b.Line("private let %s: (String) -> Void = { %s in Swift.MainActor.assumeIsolated { () -> Void in %s(%s) } }", h.name, text, target, text)
		} else {
			g.b.Line("private let %s: () -> Void = { Swift.MainActor.assumeIsolated { () -> Void in %s() } }", h.name, target)
		}
	}
}

func (g *menuGen) envFor(scope string) *celswift.Env {
	if scope == "" {
		return g.file
	}
	return g.scopes[scope]
}

func (g *menuGen) name(prefix string) string {
	g.n++
	return fmt.Sprintf("%s%d", prefix, g.n)
}

// origin numbers the item being written, as the runtime's Origin.
func (g *menuGen) origin() string {
	g.written++
	if len(g.rows) > 0 {
		return fmt.Sprintf(".each(%d, rows: [%s])", g.written, strings.Join(g.rows, ", "))
	}
	return fmt.Sprintf(".once(%d)", g.written)
}

func emitMenu(b *swift.Buf, s *spec.Spec, e *celswift.Env, scopes map[string]*celswift.Env, preview bool) (string, error) {
	// An expression is checked by lowering it, so what is not drawn is lowered
	// into a buffer nothing reads.
	unread := &menuGen{b: &swift.Buf{}, spec: s, file: e, scopes: scopes, preview: preview}
	if err := unread.items(s.Unfilled, "menu", e, ""); err != nil {
		return "", err
	}
	b.Line("func renderMenu(_ results: Results) -> [MenuNode] {")
	b.In()
	if len(s.Menu) == 0 {
		b.Line("return []")
		b.Out()
		b.Line("}")
		return b.String(), nil
	}
	b.Line("var menu: [MenuNode] = []")
	g := &menuGen{b: b, spec: s, file: e, scopes: scopes, preview: preview}
	if err := g.items(s.Menu, "menu", e, ""); err != nil {
		return "", err
	}
	// tidy, not the author: which items a poll leaves out decides which
	// separators are left with nothing beside them.
	b.Line("return tidy(menu)")
	b.Out()
	b.Line("}")
	if err := emitQuit(b, s, e, g); err != nil {
		return "", err
	}
	g.writeHooks()
	return b.String(), nil
}

func (g *menuGen) items(items []spec.Item, into string, e *celswift.Env, scope string) error {
	for _, it := range items {
		ie := e
		if it.Scope != scope {
			ie = g.envFor(it.Scope)
		}
		if err := g.item(it, into, ie); err != nil {
			return err
		}
	}
	return nil
}

func (g *menuGen) item(it spec.Item, into string, e *celswift.Env) error {
	path := it.Path()
	inner := e
	closes := 0
	first := "" // set inside an each: with a separator: whether no row is drawn yet

	if it.Each != "" {
		list, elem, err := e.LowerList(it.Each)
		if err != nil {
			return fmt.Errorf("%s.each: %w", path, err)
		}
		if it.SeparatorBefore != "" {
			first = g.name("first")
			g.b.Line("var %s = true", first)
		}
		loopVar := g.name("it")
		g.b.Line("for %s in %s {", loopVar, list)
		g.b.In()
		closes++
		inner = e.WithEach(elem, loopVar)

		key, label := "text", it.Text
		if it.IsField {
			key, label = "field", it.Field
		}
		row, err := inner.LowerTemplate(label)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", path, key, err)
		}
		g.rows = append(g.rows, row)
		defer func() { g.rows = g.rows[:len(g.rows)-1] }()
	}

	var conds []string
	if it.When != "" {
		cond, err := inner.LowerCondition(it.When)
		if err != nil {
			return fmt.Errorf("%s.when: %w", path, err)
		}
		conds = append(conds, cond)
	}
	if it.Guard != "" {
		cond, err := inner.LowerCondition(it.Guard)
		if err != nil {
			return fmt.Errorf("%s.agent: the verb's guard: %w", path, err)
		}
		conds = append(conds, cond)
	}
	if len(conds) > 0 {
		g.b.Line("if %s {", strings.Join(conds, " && "))
		g.b.In()
		closes++
	}

	// An each: decides only the lines between its rows, so its first row
	// takes no separator:; the separators written around the block are its edges.
	if it.SeparatorBefore != "" {
		cond, err := inner.LowerCondition(it.SeparatorBefore)
		if err != nil {
			return fmt.Errorf("%s.separator: %w", path, err)
		}
		if first != "" {
			cond = "!" + first + " && " + cond
		}
		g.b.Line("if %s { %s.append(.separator) }", cond, into)
	}
	if err := g.body(it, into, inner, path); err != nil {
		return err
	}
	if first != "" {
		g.b.Line("%s = false", first)
	}

	for ; closes > 0; closes-- {
		g.b.Out()
		g.b.Line("}")
	}
	return nil
}

func (g *menuGen) body(it spec.Item, into string, e *celswift.Env, path string) error {
	if it.Separator {
		g.b.Line("%s.append(.separator)", into)
		return nil
	}
	if it.IsField {
		return g.field(it, into, e, path)
	}

	title, err := e.LowerTemplate(it.Text)
	if err != nil {
		return fmt.Errorf("%s.text: %w", path, err)
	}
	look, err := itemLook(it, e, g.name)
	if err != nil {
		return err
	}

	if len(it.Menu) > 0 {
		sub, origin := g.name("sub"), g.origin()
		g.b.Line("var %s: [MenuNode] = []", sub)
		if err := g.items(it.Menu, sub, e, it.Scope); err != nil {
			return err
		}
		g.b.Line("%s.append(.submenu(%s, %s%s, origin: %s))", into, title, sub, look, origin)
		return nil
	}

	if !it.Toggle.IsZero() {
		return g.toggle(it, into, title, look, e, path)
	}

	if it.Action.Kind == spec.ActionNone {
		g.b.Line("%s.append(.item(%s, nil%s))", into, title, look)
		return nil
	}

	action, err := g.action(it.Action, e, path, it.Scope)
	if err != nil {
		return err
	}
	g.b.Line("%s.append(.item(%s, %s%s, origin: %s))", into, title, action, look, g.origin())
	return nil
}

// toggle shows the checkmark from the field as written, and flips the field
// itself, so a negated toggle still enables what is disabled.
func (g *menuGen) toggle(it spec.Item, into, title, look string, e *celswift.Env, path string) error {
	w, err := g.spec.AgentWatch(it.Scope, it.Toggle.Target)
	if err != nil {
		return fmt.Errorf("%s.toggle: %w", path, err)
	}
	on, err := e.LowerCondition(it.Toggle.Expr())
	if err != nil {
		return fmt.Errorf("%s.toggle: %w", path, err)
	}
	set, err := e.LowerCondition(it.Toggle.Target + "." + it.Toggle.Field)
	if err != nil {
		return fmt.Errorf("%s.toggle: %w", path, err)
	}
	g.b.Line("%s.append(.toggle(%s, on: %s, .agent(label: %s, plist: %s, verb: %s ? .disable : .enable)%s, origin: %s))",
		into, title, on, celswift.SwiftString(w.Label), celswift.SwiftString(w.Plist), set, look, g.origin())
	return nil
}

// field lowers the action inside a closure: the text it hands on is typed after
// the menu is built, so it cannot be lowered as data like other actions.
func (g *menuGen) field(it spec.Item, into string, e *celswift.Env, path string) error {
	placeholder, err := e.LowerTemplate(it.Field)
	if err != nil {
		return fmt.Errorf("%s.field: %w", path, err)
	}
	q := g.name("query")
	inner := e.WithQuery(q)
	action, err := g.action(it.Action, inner, path, it.Scope)
	if err != nil {
		return err
	}
	reads := "nil"
	if it.Action.Kind != spec.ActionSwift {
		reads = "[" + strings.Join(inner.Reads(), ", ") + "]"
	}
	g.b.Line("%s.append(.field(%s, { %s in %s }, reads: %s, origin: %s))", into, placeholder, q, action, reads, g.origin())
	return nil
}

// action writes the verb as data. It is lowered where the menu is built rather
// than in a closure fired later, so an item runs the arguments it showed.
func (g *menuGen) action(a spec.Action, e *celswift.Env, path, scope string) (string, error) {
	switch a.Kind {
	case spec.ActionQuit:
		return ".quit", nil

	case spec.ActionRun:
		argv, err := templateArray(e, a.Run)
		if err != nil {
			return "", fmt.Errorf("%s.run: %w", path, err)
		}
		if n := node.CommandAtHoles(a.Run); n > 0 {
			return fmt.Sprintf(".run(%s, settings: %d)", argv, n), nil
		}
		return ".run(" + argv + ")", nil

	case spec.ActionOpen:
		target, err := e.LowerURL(a.Open)
		if err != nil {
			return "", fmt.Errorf("%s.open: %w", path, err)
		}
		return ".open(" + target + ")", nil

	case spec.ActionAgent:
		w, err := g.spec.AgentWatch(scope, a.Agent)
		if err != nil {
			return "", fmt.Errorf("%s.agent: %w", path, err)
		}
		return fmt.Sprintf(".agent(label: %s, plist: %s, verb: .%s)",
			celswift.SwiftString(w.Label), celswift.SwiftString(w.Plist), a.Verb), nil

	case spec.ActionSwift:
		if g.preview {
			return ".swift({})", nil
		}
		// perch cannot check the target exists; swiftc does, in the same module.
		if q, ok := e.Query(); ok {
			return ".swift({ " + g.hook(a.Swift, true) + "(" + q + ") })", nil
		}
		return ".swift(" + g.hook(a.Swift, false) + ")", nil

	case spec.ActionWindow:
		return ".window(." + string(a.Window) + ")", nil

	case spec.ActionPost:
		target := a.PostURL
		if !node.HasHole(target) {
			target = node.StrictHTTPURL(target)
		}
		url, err := e.LowerTemplate(target)
		if err != nil {
			return "", fmt.Errorf("%s.post.url: %w", path, err)
		}
		body, keys, err := e.LowerJSON(a.PostBody)
		if err != nil {
			return "", fmt.Errorf("%s.post.body: %w", path, err)
		}
		if keys != "" {
			body += ", keys: " + keys
		}
		return ".post(url: " + url + ", body: " + body + ")", nil
	}
	return "", fmt.Errorf("%s: unknown action %v", path, a.Kind)
}

func templateArray(e *celswift.Env, argv []string) (string, error) {
	parts := make([]string, 0, len(argv))
	for _, a := range argv {
		s, err := e.LowerTemplate(a)
		if err != nil {
			return "", err
		}
		parts = append(parts, s)
	}
	return "[" + strings.Join(parts, ", ") + "]", nil
}

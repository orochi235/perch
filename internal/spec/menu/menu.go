// Package menu is the dropdown: its items, what each one does, and the
// shortcuts and quit prompts around them.
package menu

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/look"
	"github.com/orochi235/perch/v2/internal/spec/node"
)

// ActionKind is what activating a menu item does.
type ActionKind int

const (
	ActionNone ActionKind = iota
	ActionRun
	ActionOpen
	ActionPost
	ActionQuit
	ActionAgent
	ActionSwift
	ActionWindow
)

func (k ActionKind) String() string {
	switch k {
	case ActionNone:
		return "none"
	case ActionRun:
		return "run"
	case ActionOpen:
		return "open"
	case ActionPost:
		return "post"
	case ActionQuit:
		return "quit"
	case ActionAgent:
		return "agent"
	case ActionSwift:
		return "swift"
	case ActionWindow:
		return "window"
	}
	return "unknown"
}

// AgentVerb is what an agent: action does to a LaunchAgent. The set is closed
// because each one is a launchctl invocation perch writes, not the author.
type AgentVerb string

const (
	AgentStart   AgentVerb = "start"
	AgentStop    AgentVerb = "stop"
	AgentRestart AgentVerb = "restart"
	AgentEnable  AgentVerb = "enable"
	AgentDisable AgentVerb = "disable"
)

// AgentVerbs is every verb agent: accepts, in the order the docs list them.
var AgentVerbs = []AgentVerb{AgentStart, AgentStop, AgentRestart, AgentEnable, AgentDisable}

// Toggle is what a toggle: item shows checked and flips: one field perch can
// both read and write, optionally negated.
type Toggle struct {
	Target  string // <watch>, <use>.<watch> or self.<watch>
	Field   string // the only one so far is enabled
	Negated bool
}

// IsZero reports an item that is not a toggle.
func (t Toggle) IsZero() bool { return t.Target == "" }

// Expr is the condition the checkmark shows, as the author wrote it.
func (t Toggle) Expr() string {
	e := t.Target + "." + t.Field
	if t.Negated {
		return "!" + e
	}
	return e
}

// toggleFields are what toggle: can flip, each with what perch does to flip it.
var toggleFields = []string{"enabled"}

// WindowVerb is what a window: action does to the declared window.
type WindowVerb string

const (
	WindowOpen   WindowVerb = "open"
	WindowClose  WindowVerb = "close"
	WindowReload WindowVerb = "reload"
)

// WindowVerbs is every verb window: accepts, in the order the docs list them.
var WindowVerbs = []WindowVerb{WindowOpen, WindowClose, WindowReload}

// Action is the single verb an item carries. Run is argv and never a shell.
type Action struct {
	Kind     ActionKind
	Run      []string
	Open     string
	PostURL  string
	PostBody string // compact JSON, template holes preserved
	Agent    string // ActionAgent: <watch>, <use>.<watch> or self.<watch>
	Verb     AgentVerb
	Swift    string // ActionSwift: a dotted path, Type.method
	Window   WindowVerb
}

// Item is one menu entry: a separator, a label, or a label with an action,
// optionally repeated with each: and guarded with when:.
type Item struct {
	Separator bool
	Text      string
	// IsField marks a search field, and Field is its placeholder, which may be "".
	IsField bool
	Field   string
	// Toggle is what a checkmark item reads and flips; set, the item is a toggle.
	Toggle Toggle
	Icon   look.Icon
	Badges look.Badges
	Look   Look
	// SeparatorBefore is a condition: while it holds, a separator is drawn right
	// before the item, so an each: can split its rows into groups.
	SeparatorBefore string
	When            string
	Each            string
	Menu            []Item
	Action          Action
	// Scope is the use this item came from, or "" for the file's own.
	Scope string
	// Guard is a condition perch adds beside When: what an agent: verb or a toggle:
	// needs to work, or the header: of a submenu nothing fills, which shows only as
	// that header. It is empty for other items.
	Guard string

	outlet   string // set with isOutlet: the outlet's name, "" for the default
	isOutlet bool
	path     string // where the author wrote it, for errors after placement
}

// Path is where the author wrote the item: menu[2], or a template's
// use.<name> (<file>): menu.<outlet>[0].
func (it Item) Path() string { return it.path }

// Outlet is the name of the outlet this entry marks, "" for the default, and
// whether it is one. None is left once template.PlaceMenu has run.
func (it Item) Outlet() (name string, ok bool) { return it.outlet, it.isOutlet }

// Shows reports whether the item draws anything as written. A value with a hole
// counts, since what it gives is known only once the app polls.
func (it Item) Shows() bool {
	return it.IsField || strings.TrimSpace(it.Text) != "" || strings.TrimSpace(it.Look.Subtitle) != "" ||
		!it.Icon.IsZero() || !it.Badges.IsZero()
}

// itemFields keeps each value as its node: decoded, a key written empty reads
// as one left out, and a number or a boolean as text.
type itemFields struct {
	Text      yaml.Node `yaml:"text"`
	Field     yaml.Node `yaml:"field"`
	Toggle    yaml.Node `yaml:"toggle"`
	Icon      yaml.Node `yaml:"icon"`
	Badges    yaml.Node `yaml:"badges"`
	Size      yaml.Node `yaml:"size"`
	Weight    yaml.Node `yaml:"weight"`
	Indent    yaml.Node `yaml:"indent"`
	Enabled   yaml.Node `yaml:"enabled"`
	Subtitle  yaml.Node `yaml:"subtitle"`
	Key       yaml.Node `yaml:"key"`
	Header    yaml.Node `yaml:"header"`
	Gutter    yaml.Node `yaml:"gutter"`
	Separator yaml.Node `yaml:"separator"`
	When      yaml.Node `yaml:"when"`
	Each      yaml.Node `yaml:"each"`
	Menu      yaml.Node `yaml:"menu"`

	actionFields `yaml:",inline"`
}

// actionFields are the keys that name an action. A quit button takes some of them.
type actionFields struct {
	Run    yaml.Node `yaml:"run"`
	Open   yaml.Node `yaml:"open"`
	Post   yaml.Node `yaml:"post"`
	Quit   yaml.Node `yaml:"quit"`
	Agent  yaml.Node `yaml:"agent"`
	Swift  yaml.Node `yaml:"swift"`
	Window yaml.Node `yaml:"window"`
}

type rawPost struct {
	URL  yaml.Node `yaml:"url"`
	Body yaml.Node `yaml:"body"`
}

func Parse(n *yaml.Node, path string) ([]Item, error) {
	return parseItems(n, path, false)
}

// parseItems reads a list of items; repeated says an each: above draws the
// whole list more than once.
func parseItems(n *yaml.Node, path string, repeated bool) ([]Item, error) {
	if n == nil || n.Kind == 0 {
		return nil, nil
	}
	if n.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("%s: want a list of menu items", path)
	}
	out := make([]Item, 0, len(n.Content))
	for i, c := range n.Content {
		it, err := parseItem(c, fmt.Sprintf("%s[%d]", path, i), repeated)
		if err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, nil
}

func parseItem(n *yaml.Node, path string, repeated bool) (Item, error) {
	if name, ok, err := node.OutletMark(n, path); err != nil {
		return Item{}, err
	} else if ok {
		return Item{outlet: name, isOutlet: true, path: path}, nil
	}
	if n.Kind == yaml.ScalarNode {
		if n.Value == "separator" {
			return Item{Separator: true, path: path}, nil
		}
		return Item{}, fmt.Errorf("%s: bare %q is not a menu item; only 'separator' and 'outlet' are", path, n.Value)
	}
	if n.Kind != yaml.MappingNode {
		return Item{}, fmt.Errorf("%s: want a menu item mapping", path)
	}

	var f itemFields
	if err := node.Strict(n, &f, path); err != nil {
		return Item{}, err
	}

	when, err := node.Condition(&f.When, path+".when")
	if err != nil {
		return Item{}, err
	}
	each, err := node.Expression(&f.Each, path+".each", "an expression naming a list", "leave the key out for one item")
	if err != nil {
		return Item{}, err
	}
	separator, err := node.Switch(&f.Separator, path+".separator", "leave the key out to draw no line")
	if err != nil {
		return Item{}, err
	}
	text, err := node.String(&f.Text, path+".text")
	if err != nil {
		return Item{}, err
	}
	repeated = repeated || each != ""
	sub, err := parseItems(&f.Menu, path+".menu", repeated)
	if err != nil {
		return Item{}, err
	}
	act, err := actionFrom(f.actionFields, path)
	if err != nil {
		return Item{}, err
	}
	icon, err := look.ParseIcon(&f.Icon, path+".icon", look.HolesAllowed)
	if err != nil {
		return Item{}, err
	}
	badges, err := look.ParseBadges(&f.Badges, path+".badges")
	if err != nil {
		return Item{}, err
	}
	lk, err := parseLook(f, path)
	if err != nil {
		return Item{}, err
	}
	if err := checkLook(f, lk, act, sub, repeated, path); err != nil {
		return Item{}, err
	}
	// Refused here, not in validation: an outlet nothing fills empties the submenu.
	if len(sub) > 0 && act.Kind != ActionNone {
		return Item{}, fmt.Errorf("%s: has a submenu and %s action; opening a submenu supersedes the action, so it would never run", path, node.WithArticle(act.Kind.String()))
	}
	isField := f.Field.Kind != 0
	var placeholder string
	if isField {
		if node.IsNull(&f.Field) {
			return Item{}, fmt.Errorf("%s.field: empty; write the placeholder, or \"\" for none", path)
		}
		if placeholder, err = node.String(&f.Field, path+".field"); err != nil {
			return Item{}, err
		}
		if err := checkField(f, text, lk, act, sub, icon, badges, path); err != nil {
			return Item{}, err
		}
	}
	var tog Toggle
	if f.Toggle.Kind != 0 {
		src, err := clickTarget(&f.Toggle, path+".toggle")
		if err != nil {
			return Item{}, err
		}
		if tog, err = parseToggle(src, path); err != nil {
			return Item{}, err
		}
		if err := checkToggle(f, act, sub, path); err != nil {
			return Item{}, err
		}
	}
	if f.Text.Kind == 0 {
		text = defaultLabel(act, tog)
	}
	return Item{Text: text, IsField: isField, Field: placeholder, Toggle: tog, Icon: icon, Badges: badges, Look: lk, SeparatorBefore: separator, When: when, Each: each, Menu: sub, Action: act, path: path}, nil
}

// parseToggle reads [!]<target>.<field>. Anything richer has no single value a
// click could flip, so it is refused rather than guessed at.
func parseToggle(src, path string) (Toggle, error) {
	var t Toggle
	expr := strings.TrimSpace(src)
	if rest, ok := strings.CutPrefix(expr, "!"); ok {
		t.Negated, expr = true, strings.TrimSpace(rest)
	}
	i := strings.LastIndex(expr, ".")
	if i < 0 || !togglePath.MatchString(expr) {
		return t, fmt.Errorf("%s.toggle: %q is not something a click can flip; toggle: takes <watch>.enabled, or !<watch>.enabled to show the checkmark the other way round. For a condition, use when:", path, src)
	}
	t.Target, t.Field = expr[:i], expr[i+1:]
	if !slices.Contains(toggleFields, t.Field) {
		return t, fmt.Errorf("%s.toggle: %q is not something perch can flip; it flips a launchagent watch's %s", path, t.Field, strings.Join(toggleFields, ", "))
	}
	return t, nil
}

var togglePath = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*){1,2}$`)

// checkToggle refuses what a toggle: item cannot also be: its click is the flip.
func checkToggle(f itemFields, act Action, sub []Item, path string) error {
	switch {
	case act.Kind != ActionNone:
		return fmt.Errorf("%s: a toggle: item flips what it names when clicked, so it takes no %s action", path, act.Kind)
	case len(sub) > 0:
		return fmt.Errorf("%s: a toggle: item takes no submenu; clicking it is the flip", path)
	case f.Field.Kind != 0:
		return fmt.Errorf("%s: an item is a toggle: or a field:, not both", path)
	}
	return nil
}

// checkField refuses what a field: item cannot use: everything but an action
// that can take the typed text.
func checkField(f itemFields, text string, l Look, act Action, sub []Item, icon look.Icon, badges look.Badges, path string) error {
	switch {
	case len(sub) > 0:
		return fmt.Errorf("%s: a field: item takes no submenu; Enter cannot open one", path)
	case text != "":
		return fmt.Errorf("%s: a field: item takes no text:; its placeholder is its label", path)
	case !icon.IsZero():
		return fmt.Errorf("%s: a field: item takes no icon:; the search field draws its own", path)
	case !badges.IsZero():
		return fmt.Errorf("%s: a field: item takes no badges:; it has no label to set them beside", path)
	case f.Size.Kind != 0 || f.Indent.Kind != 0 || l.Weight != "" || l.Subtitle != "" || f.Key.Kind != 0 || l.Header != "" || l.Enabled != "":
		return fmt.Errorf("%s: a field: item takes no size:, weight:, indent:, subtitle:, key:, header: or enabled:; the search field draws itself", path)
	}
	switch act.Kind {
	case ActionRun, ActionOpen, ActionPost, ActionSwift:
		return nil
	case ActionNone:
		return fmt.Errorf("%s: a field: item needs an action to hand the text to: run, open, post or swift", path)
	}
	return fmt.Errorf("%s: a field: item cannot take %s action; it does nothing with typed text. Use run, open, post or swift", path, node.WithArticle(act.Kind.String()))
}

// checkClickTarget refuses a key that says what a click does, written with
// nothing after it.
func checkClickTarget(n *yaml.Node, path string) error {
	if n.Kind != 0 && node.IsBlank(n) {
		return fmt.Errorf("%s: empty, so a click would do nothing; give it a value or leave the key out", path)
	}
	return nil
}

// clickTarget reads such a key whose value is a string.
func clickTarget(n *yaml.Node, path string) (string, error) {
	if err := checkClickTarget(n, path); err != nil {
		return "", err
	}
	return node.String(n, path)
}

// actionFrom reads the action of the item or button at path.
func actionFrom(f actionFields, path string) (Action, error) {
	var a Action
	if err := checkClickTarget(&f.Run, path+".run"); err != nil {
		return a, err
	}
	run, err := node.Strings(&f.Run, path+".run")
	if err != nil {
		return a, err
	}
	var verbs []string
	if run != nil {
		verbs = append(verbs, "run")
		a.Kind, a.Run = ActionRun, run
	}
	if f.Open.Kind != 0 {
		verbs = append(verbs, "open")
		target, err := clickTarget(&f.Open, path+".open")
		if err != nil {
			return a, err
		}
		a.Kind, a.Open = ActionOpen, target
	}
	if f.Post.Kind != 0 {
		verbs = append(verbs, "post")
		if err := checkClickTarget(&f.Post, path+".post"); err != nil {
			return a, err
		}
		var post rawPost
		if err := node.Strict(&f.Post, &post, path+".post"); err != nil {
			return a, err
		}
		url, err := node.String(&post.URL, path+".post.url")
		if err != nil {
			return a, err
		}
		body, err := node.JSON(&post.Body)
		if err != nil {
			return a, fmt.Errorf("%s.post.body: %w", path, err)
		}
		a.Kind, a.PostURL, a.PostBody = ActionPost, url, body
	}
	if err := checkClickTarget(&f.Quit, path+".quit"); err != nil {
		return a, err
	}
	quit, err := node.Bool(&f.Quit, path+".quit")
	if err != nil {
		return a, err
	}
	if quit {
		verbs = append(verbs, "quit")
		a.Kind = ActionQuit
	}
	if f.Agent.Kind != 0 {
		verbs = append(verbs, "agent")
		src, err := clickTarget(&f.Agent, path+".agent")
		if err != nil {
			return a, err
		}
		name, verb, err := parseAgentAction(src, path)
		if err != nil {
			return a, err
		}
		a.Kind, a.Agent, a.Verb = ActionAgent, name, verb
	}
	if f.Swift.Kind != 0 {
		verbs = append(verbs, "swift")
		src, err := clickTarget(&f.Swift, path+".swift")
		if err != nil {
			return a, err
		}
		target, err := parseSwiftAction(src, path)
		if err != nil {
			return a, err
		}
		a.Kind, a.Swift = ActionSwift, target
	}
	if f.Window.Kind != 0 {
		verbs = append(verbs, "window")
		src, err := clickTarget(&f.Window, path+".window")
		if err != nil {
			return a, err
		}
		verb, err := parseWindowAction(src, path)
		if err != nil {
			return a, err
		}
		a.Kind, a.Window = ActionWindow, verb
	}
	if len(verbs) > 1 {
		return a, fmt.Errorf("%s: has %v; an item takes at most one of run, open, post, quit, agent, swift or window", path, verbs)
	}
	return a, nil
}

// parseAgentAction reads `<target>.<verb>`, where the target is a watch, a
// use's watch, or self's inside a template. The verb is always the last
// segment, and no verb holds a dot.
func parseAgentAction(src, path string) (string, AgentVerb, error) {
	i := strings.LastIndex(src, ".")
	if i < 0 {
		return "", "", fmt.Errorf("%s.agent: %q names no verb; write <watch>.%s", path, src, strings.Join(verbList(), ", <watch>."))
	}
	target, rest := src[:i], src[i+1:]
	for _, v := range AgentVerbs {
		if rest == string(v) {
			return target, v, nil
		}
	}
	return "", "", fmt.Errorf("%s.agent: %q is not something perch can do to a LaunchAgent; it does %s", path, rest, strings.Join(verbList(), ", "))
}

// swiftPath is Type.method: two Swift identifiers and one dot. A letter is one
// of any script, and what else Swift asks of a name is left to swiftc. Dotted rather
// than bare so a hand-written name cannot collide with an emitted one —
// Controller, Results, Draw, Watcher, renderFace, renderMenu.
var swiftPath = regexp.MustCompile(`^[\p{L}_][\p{L}\p{M}\p{N}_]*\.[\p{L}_][\p{L}\p{M}\p{N}_]*$`)

func parseSwiftAction(src, path string) (string, error) {
	if !swiftPath.MatchString(src) {
		return "", fmt.Errorf("%s.swift: %q is not <Type>.<method>; swift: names a static method in menubar/Sources/, e.g. Dash.showPreferences", path, src)
	}
	if strings.HasPrefix(src, "Swift.") {
		return "", fmt.Errorf("%s.swift: %q needs a type named Swift, which hides Swift's own module from the Swift perch writes; give the type another name", path, src)
	}
	return src, nil
}

// parseWindowAction reads a bare verb. There is one window per app, so unlike
// agent: there is nothing to name.
func parseWindowAction(src, path string) (WindowVerb, error) {
	names := make([]string, 0, len(WindowVerbs))
	for _, v := range WindowVerbs {
		if src == string(v) {
			return v, nil
		}
		names = append(names, string(v))
	}
	return "", fmt.Errorf("%s.window: %q is not something perch can do to a window; it does %s", path, src, strings.Join(names, ", "))
}

func verbList() []string {
	out := make([]string, 0, len(AgentVerbs))
	for _, v := range AgentVerbs {
		out = append(out, string(v))
	}
	return out
}

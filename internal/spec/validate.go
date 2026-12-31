package spec

import (
	"fmt"
	"slices"
	"strings"

	"github.com/orochi235/perch/v2/internal/spec/look"
	"github.com/orochi235/perch/v2/internal/spec/menu"
	"github.com/orochi235/perch/v2/internal/spec/node"
	"github.com/orochi235/perch/v2/internal/spec/template"
	"github.com/orochi235/perch/v2/internal/spec/watch"
)

// validateIdentity checks the two values install paths are built from.
func (s *Spec) validateIdentity() error {
	if s.App.Name == "" {
		return fmt.Errorf("app.name: required")
	}
	if err := node.CheckAppName(s.App.Name); err != nil {
		return err
	}
	if s.App.ID == "" {
		return fmt.Errorf("app.id: required (the bundle identifier, e.g. dev.example.menubar)")
	}
	return node.CheckAppID(s.App.ID)
}

func (s *Spec) validate() error {
	if err := s.validateIdentity(); err != nil {
		return err
	}
	if s.App.Icon.IsZero() {
		return fmt.Errorf("app.icon: required (an SF Symbol name, or {asset: <name>} for a file in menubar/Icons)")
	}
	if err := look.CheckTint(s.App.Icon, s.App.Tint, "app.tint"); err != nil {
		return err
	}
	if s.App.Interval <= 0 {
		return fmt.Errorf("app.interval: required and must be positive, got %v", s.App.Interval)
	}
	if s.Window != nil {
		if err := s.Window.validate(); err != nil {
			return err
		}
		if err := s.Window.checkHotkey(s.App.Hotkey); err != nil {
			return err
		}
	}
	seen := map[string]bool{}
	for _, w := range s.Watches {
		seen[w.Name] = true
		if err := w.Validate(); err != nil {
			return err
		}
	}
	for _, u := range s.Uses {
		if seen[u.Name] {
			return fmt.Errorf("use.%s: %q is already a watch; an expression names watches and uses the same way, so it could not tell them apart", u.Name, u.Name)
		}
		where := u.Where() + ": "
		for _, w := range u.Watches {
			if err := w.Validate(); err != nil {
				return fmt.Errorf("%s%w", where, err)
			}
		}
		if err := template.CheckStates(u.States, u.Watches, nil, where); err != nil {
			return err
		}
	}
	if err := s.validateStates(); err != nil {
		return err
	}
	for i, r := range s.Status {
		// A rule replaces the icon and the tint separately, so it can pair
		// either one with the other's app-wide value.
		icon, tint := s.App.Icon, s.App.Tint
		if !r.Icon.IsZero() {
			icon = r.Icon
		}
		if !r.Tint.IsZero() {
			tint = r.Tint
		}
		if err := look.CheckTint(icon, tint, r.Path()); err != nil {
			return err
		}
		if r.When == "" && i != len(s.Status)-1 {
			return fmt.Errorf("%s: a rule with no when: always matches, so it must be last; %d rule(s) after it can never apply", r.Path(), len(s.Status)-1-i)
		}
	}
	if err := s.validateQuit(); err != nil {
		return err
	}
	if err := checkItemKeys(s.Menu, s.App.Hotkey); err != nil {
		return err
	}
	return s.validateItems(s.Menu, !s.App.NoGutter, "app.gutter")
}

// checkItemKeys refuses an item whose key: is app.hotkey. The system gives the
// hotkey its keys even while the menu is open, so the item would never see them.
// A condition on the item changes nothing: the clash is there whenever it shows.
func checkItemKeys(items []menu.Item, h Hotkey) error {
	if !h.IsSet() {
		return nil
	}
	for _, it := range items {
		if it.Look.Key == h {
			return fmt.Errorf("%s.key: %s is app.hotkey, which takes it even while the menu is open, so it could never run this item; pick another", it.Path(), h)
		}
		if err := checkItemKeys(it.Menu, h); err != nil {
			return err
		}
	}
	return nil
}

// validateItems reports each item at it.Path(), where the author wrote it, so a
// template's items already name their use and file.
// A toggle in a menu without a gutter is refused: its checkmark would have
// nowhere to draw. gutterAt names the key that took the gutter away.
func (s *Spec) validateItems(items []menu.Item, gutter bool, gutterAt string) error {
	if err := checkSharedKeys(items); err != nil {
		return err
	}
	for _, it := range items {
		if !gutter && !it.Toggle.IsZero() {
			return fmt.Errorf("%s: a toggle: draws its checkmark in the menu's gutter, which %s: false takes away", it.Path(), gutterAt)
		}
		if err := s.validateAction(it.Action, it.Path(), it.Scope); err != nil {
			return err
		}
		if (it.Action.Kind != ActionNone || !it.Toggle.IsZero()) && !it.Shows() {
			return fmt.Errorf("%s: draws a blank row that acts when clicked; give it a text: or an icon:", it.Path())
		}
		if !it.Toggle.IsZero() {
			if _, err := s.AgentWatch(it.Scope, it.Toggle.Target); err != nil {
				return fmt.Errorf("%s.toggle: %w", it.Path(), err)
			}
		}
		if err := s.validateItems(it.Menu, !it.Look.NoGutter, it.Path()+".gutter"); err != nil {
			return err
		}
	}
	return nil
}

// checkSharedKeys refuses two items of one menu that a shortcut cannot choose
// between. Items with a condition may be alternatives, like a Start and a Stop,
// so only two that are always there and live are sure to clash.
func checkSharedKeys(items []menu.Item) error {
	holder := map[menu.Hotkey]string{}
	for _, it := range items {
		key := it.Look.Key
		if !key.IsSet() || it.When != "" || it.Guard != "" || it.Look.Enabled != "" {
			continue
		}
		if first, taken := holder[key]; taken {
			return fmt.Errorf("%s.key: %s is already the shortcut of %s, in the same menu, so it could run only one of them", it.Path(), key, first)
		}
		holder[key] = it.Path()
	}
	return nil
}

func (s *Spec) validateAction(a menu.Action, path, scope string) error {
	switch a.Kind {
	case ActionRun:
		return node.CheckArgvHoles(path+".run", a.Run)
	case ActionOpen:
		return node.CheckPathHoles(path+".open", a.Open)
	case ActionPost:
		if strings.TrimSpace(a.PostURL) == "" {
			return fmt.Errorf("%s.post: needs a url", path)
		}
		if err := node.CheckHTTPURLHoles(path+".post.url", a.PostURL); err != nil {
			return err
		}
	case ActionAgent:
		if _, err := s.AgentWatch(scope, a.Agent); err != nil {
			return fmt.Errorf("%s.agent: %w", path, err)
		}
	case ActionWindow:
		if s.Window == nil {
			return fmt.Errorf("%s.window: this file declares no window: block, so there is nothing to %s", path, a.Window)
		}
	}
	return nil
}

// AgentWatch finds the launchagent watch an agent: target names, as seen from
// an item in scope: "" for the file's own, or the use a template's item came
// from. A target is <watch>, <use>.<watch>, or self.<watch> inside a template.
func (s *Spec) AgentWatch(scope, target string) (watch.Watch, error) {
	parts := strings.Split(target, ".")
	if len(parts) > 2 || slices.Contains(parts, "") {
		return watch.Watch{}, fmt.Errorf("%q is not <watch>, <use>.<watch> or self.<watch>", target)
	}
	if parts[0] == "self" && scope == "" {
		return watch.Watch{}, fmt.Errorf("%q: self is bound only inside a template, where it is that use", target)
	}
	if len(parts) == 1 {
		switch {
		case target == "self":
			u, _ := s.use(scope)
			agents := watch.AgentNames("self.", u.Watches)
			list := ""
			if len(agents) > 0 {
				list = "; the launchagent watches are " + strings.Join(agents, ", ")
			}
			return watch.Watch{}, fmt.Errorf("%q is the use itself; name one of its watches, e.g. self.<watch>.<verb>%s", target, list)
		case scope != "":
			return watch.Watch{}, fmt.Errorf("%q: a template sees only self, so name its watch as self.%s", target, target)
		}
		return watch.AgentIn("", target, s.Watches, "this file")
	}
	useName := parts[0]
	switch {
	case useName == "self":
		useName = scope
	case scope != "":
		return watch.Watch{}, fmt.Errorf("%q: a template sees only self, so write self.%s", target, parts[1])
	}
	if u, ok := s.use(useName); ok {
		return watch.AgentIn(parts[0]+".", parts[1], u.Watches, "use."+u.Name)
	}
	if i := slices.IndexFunc(s.Watches, func(w watch.Watch) bool { return w.Name == useName }); i >= 0 {
		if s.Watches[i].Kind != watch.WatchLaunchAgent {
			return watch.Watch{}, fmt.Errorf("%q: %q is %s watch, not a use, and agent: acts only on a launchagent watch", target, useName, node.WithArticle(s.Watches[i].Kind.String()))
		}
		return watch.Watch{}, fmt.Errorf("%q: %q is a watch, not a use; write %s.<verb>", target, useName, useName)
	}
	if len(s.Uses) == 0 {
		return watch.Watch{}, fmt.Errorf("%q: no use named %q, and this file declares no use: block", target, useName)
	}
	names := make([]string, len(s.Uses))
	for i, u := range s.Uses {
		names[i] = u.Name
	}
	return watch.Watch{}, fmt.Errorf("%q: no use named %q; the uses are %s", target, useName, strings.Join(names, ", "))
}

func (s *Spec) use(name string) (template.Use, bool) {
	for _, u := range s.Uses {
		if u.Name == name {
			return u, true
		}
	}
	return template.Use{}, false
}

// validateQuit checks the ordering and the parts an expression cannot supply.
func (s *Spec) validateQuit() error {
	for i, r := range s.App.Quit {
		path := fmt.Sprintf("app.quit[%d]", i)
		if strings.TrimSpace(r.Confirm) == "" {
			return fmt.Errorf("%s.confirm: required; a rule with nothing to ask is a rule that quits, which is what leaving the rule out already does", path)
		}
		if r.When == "" && i != len(s.App.Quit)-1 {
			return fmt.Errorf("%s: a rule with no when: always matches, so it must be last; %d rule(s) after it can never apply", path, len(s.App.Quit)-1-i)
		}
		if r.When != "" && i == len(s.App.Quit)-1 {
			return fmt.Errorf("%s: the last rule takes no when:, so that quitting always asks; add a rule with no when: after it", path)
		}
		for j, b := range r.Buttons {
			bp := fmt.Sprintf("%s.buttons[%d]", path, j)
			switch label := strings.TrimSpace(b.Text); {
			case label == "":
				return fmt.Errorf("%s.text: required; a button with no label cannot be told from Cancel", bp)
			case strings.EqualFold(label, "Cancel"):
				return fmt.Errorf("%s.text: perch adds Cancel itself, after the buttons listed here, and every one of those quits; leave it out, or name what it does", bp)
			}
			if err := s.validateAction(b.Action, bp, ""); err != nil {
				return err
			}
		}
	}
	return nil
}

// validateStates checks what can be checked without reading an expression. A
// condition naming a state declared after it needs no check of its own: the
// backend declares states in order, so the name is simply not bound yet.
func (s *Spec) validateStates() error { return template.CheckStates(s.States, s.Watches, s.Uses, "") }

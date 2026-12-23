package spec

import (
	"github.com/orochi235/perch/v2/internal/spec/look"
	"github.com/orochi235/perch/v2/internal/spec/menu"
	"github.com/orochi235/perch/v2/internal/spec/watch"
)

// Icons is every icon the spec names, keyed by the path to report an error
// against. The app's own icon is always present; a status rule or menu item
// contributes one only where it sets one, and a templated one not at all, since
// its name is not known until the app polls.
func (s *Spec) Icons() map[string]look.Icon {
	out := map[string]look.Icon{"app.icon": s.App.Icon}
	for _, r := range s.Status {
		if !r.Icon.IsZero() {
			out[r.Path()+".icon"] = r.Icon
		}
	}
	menuIcons(s.Menu, out)
	menuIcons(s.Unfilled, out)
	return out
}

func menuIcons(items []menu.Item, out map[string]look.Icon) {
	for _, it := range items {
		if !it.Icon.IsZero() && !it.Icon.Templated() {
			out[it.Path()+".icon"] = it.Icon
		}
		menuIcons(it.Menu, out)
	}
}

// TintsMenu reports whether any tint, the app's or a status rule's, asks for
// the dropdown to be tinted.
func (s *Spec) TintsMenu() bool {
	if s.App.Tint.Menu {
		return true
	}
	for _, r := range s.Status {
		if r.Tint.Menu {
			return true
		}
	}
	return false
}

// AllWatches is every watch polled: the file's, then each use's, in use: order.
func (s *Spec) AllWatches() []watch.Watch {
	out := append([]watch.Watch(nil), s.Watches...)
	for _, u := range s.Uses {
		out = append(out, u.Watches...)
	}
	return out
}

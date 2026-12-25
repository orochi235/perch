package spec

import (
	"iter"

	"github.com/orochi235/perch/v2/internal/spec/look"
	"github.com/orochi235/perch/v2/internal/spec/menu"
	"github.com/orochi235/perch/v2/internal/spec/watch"
)

// Icons is every icon the spec names, with the path to report an error against:
// the app's own, always present, then each status rule's and menu item's that
// sets one, in the order the spec holds them, so the first error found is the
// same on every build. A templated one is left out, since its name is not known
// until the app polls.
func (s *Spec) Icons() iter.Seq2[string, look.Icon] {
	return func(yield func(string, look.Icon) bool) {
		if !yield("app.icon", s.App.Icon) {
			return
		}
		for _, r := range s.Status {
			if !r.Icon.IsZero() && !yield(r.Path()+".icon", r.Icon) {
				return
			}
		}
		_ = menuIcons(s.Menu, yield) && menuIcons(s.Unfilled, yield)
	}
}

// menuIcons yields the items' icons and reports whether to go on.
func menuIcons(items []menu.Item, yield func(string, look.Icon) bool) bool {
	for _, it := range items {
		if !it.Icon.IsZero() && !it.Icon.Templated() && !yield(it.Path()+".icon", it.Icon) {
			return false
		}
		if !menuIcons(it.Menu, yield) {
			return false
		}
	}
	return true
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

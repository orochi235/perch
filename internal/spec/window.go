package spec

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/node"
)

// Window is the one WebKit window an app may declare. One per app, matching
// one status item per app, which is why nothing names it.
type Window struct {
	URL    string
	Title  string
	Width  int
	Height int
	// Zoom is nil when the author asked for no zoom controls, which is what
	// leaves Actual Size, Zoom In and Zoom Out out of the View menu.
	Zoom *Zoom
}

// Zoom bounds the page zoom. Clamped so a stray Cmd-+ cannot zoom a page into
// uselessness.
type Zoom struct {
	Min  float64
	Max  float64
	Step float64
}

const (
	defaultWindowWidth  = 1024
	defaultWindowHeight = 768
)

type rawWindow struct {
	URL   yaml.Node `yaml:"url"`
	Title yaml.Node `yaml:"title"`
	Size  yaml.Node `yaml:"size"`
	Zoom  yaml.Node `yaml:"zoom"`
}

type rawZoom struct {
	Min  float64 `yaml:"min"`
	Max  float64 `yaml:"max"`
	Step float64 `yaml:"step"`
}

// parseWindow reads the window: block. appName is the title's default, so an
// app that wants its own name on the window says nothing.
func parseWindow(n *yaml.Node, appName string) (*Window, error) {
	if n == nil || n.Kind == 0 {
		return nil, nil
	}
	var raw rawWindow
	if err := node.Strict(n, &raw, "window"); err != nil {
		return nil, err
	}
	width, height, err := parseWindowSize(&raw.Size)
	if err != nil {
		return nil, err
	}
	url, err := node.String(&raw.URL, "window.url")
	if err != nil {
		return nil, err
	}
	title, err := node.StringOr(&raw.Title, "window.title", appName)
	if err != nil {
		return nil, err
	}
	// A default title is app.name's text, not one the author wrote here.
	for _, f := range []struct {
		key string
		n   *yaml.Node
		v   string
	}{{"url", &raw.URL, url}, {"title", &raw.Title, title}} {
		if f.n.Kind != 0 && node.HasHole(f.v) {
			return nil, fmt.Errorf("window.%s: takes no {{ }} holes; the window's values are fixed at build", f.key)
		}
	}
	w := &Window{URL: url, Title: title, Width: width, Height: height}
	if raw.Zoom.Kind != 0 {
		if node.IsNull(&raw.Zoom) {
			return nil, fmt.Errorf("window.zoom: want a mapping with min, max and step")
		}
		var zoom rawZoom
		if err := node.Strict(&raw.Zoom, &zoom, "window.zoom"); err != nil {
			return nil, err
		}
		w.Zoom = &Zoom{Min: zoom.Min, Max: zoom.Max, Step: zoom.Step}
	}
	return w, nil
}

// parseWindowSize reads [width, height], or the default when size: is left out.
func parseWindowSize(n *yaml.Node) (width, height int, err error) {
	if n.Kind == 0 {
		return defaultWindowWidth, defaultWindowHeight, nil
	}
	if n.Kind != yaml.SequenceNode {
		return 0, 0, fmt.Errorf("window.size: want [width, height]")
	}
	if len(n.Content) != 2 {
		return 0, 0, fmt.Errorf("window.size: want [width, height], got %d value(s)", len(n.Content))
	}
	var size [2]int
	for i, c := range n.Content {
		// yaml.v3 drops a float's fraction on the way into an int.
		var exact float64
		if c.Decode(&size[i]) != nil || c.Decode(&exact) != nil || float64(size[i]) != exact {
			return 0, 0, fmt.Errorf("window.size[%d]: want a whole number of points, got %q", i, c.Value)
		}
	}
	return size[0], size[1], nil
}

// WindowShortcut is a shortcut the window's main menu answers, and its command.
type WindowShortcut struct {
	Keys    Hotkey
	Command string
}

// Shortcuts is every shortcut the window's main menu answers. The backend's
// MainMenu binds the same ones, and a test there holds the two together.
func (w *Window) Shortcuts() []WindowShortcut {
	cmd := func(key string) Hotkey { return Hotkey{Cmd: true, Key: key} }
	out := []WindowShortcut{
		{cmd("h"), "Hide"},
		{Hotkey{Cmd: true, Opt: true, Key: "h"}, "Hide Others"},
		{Hotkey{Cmd: true, Opt: true, Key: "q"}, "Quit"},
		{cmd("w"), "Close"},
		{cmd("q"), "Close Window"},
		{cmd("z"), "Undo"},
		{Hotkey{Cmd: true, Shift: true, Key: "z"}, "Redo"},
		{cmd("x"), "Cut"},
		{cmd("c"), "Copy"},
		{cmd("v"), "Paste"},
		{cmd("a"), "Select All"},
		{cmd("r"), "Reload"},
		{cmd("m"), "Minimize"},
	}
	if w.Zoom != nil {
		out = append(out,
			WindowShortcut{cmd("0"), "Actual Size"},
			// The menu says +, which is typed with shift.
			WindowShortcut{Hotkey{Cmd: true, Shift: true, Key: "="}, "Zoom In"},
			WindowShortcut{cmd("-"), "Zoom Out"})
	}
	return out
}

// checkHotkey refuses an app.hotkey the window's main menu needs: the system
// hands it to the hotkey first, so the command would never see it. It knows only
// the US layout; on any other, the running app decides.
func (w *Window) checkHotkey(h Hotkey) error {
	for _, s := range w.Shortcuts() {
		if s.Keys == h {
			return fmt.Errorf("app.hotkey: %s is %s in the window's menu, and a hotkey takes it from every app, this one included; pick another", h, s.Command)
		}
	}
	return nil
}

func (w *Window) validate() error {
	if w.URL == "" {
		return fmt.Errorf("window.url: required (the page the window loads)")
	}
	if err := node.CheckHTTPURL("window.url", w.URL); err != nil {
		return err
	}
	if w.Width <= 0 || w.Height <= 0 {
		return fmt.Errorf("window.size: both values must be positive, got %dx%d", w.Width, w.Height)
	}
	if z := w.Zoom; z != nil {
		for _, f := range []struct {
			key string
			v   float64
		}{{"min", z.Min}, {"max", z.Max}, {"step", z.Step}} {
			if err := node.Finite("window.zoom."+f.key, f.v); err != nil {
				return err
			}
		}
		if z.Min <= 0 || z.Max <= 0 || z.Step <= 0 {
			return fmt.Errorf("window.zoom: min, max and step must all be positive, got %v/%v/%v", z.Min, z.Max, z.Step)
		}
		if z.Min >= z.Max {
			return fmt.Errorf("window.zoom: min %v is not below max %v, so there is nothing to zoom between", z.Min, z.Max)
		}
		if z.Min > 1 || z.Max < 1 {
			return fmt.Errorf("window.zoom: %v to %v leaves out 1.0, which the window opens at and Actual Size returns to", z.Min, z.Max)
		}
	}
	return nil
}

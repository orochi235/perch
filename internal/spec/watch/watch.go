// Package watch is what a spec polls, and the shape of the JSON it expects.
package watch

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/node"
)

// WatchKind is which of the three sources a watch polls.
type WatchKind int

const (
	WatchRun WatchKind = iota
	WatchHTTP
	WatchExists
	WatchLaunchAgent
)

func (k WatchKind) String() string {
	switch k {
	case WatchRun:
		return "run"
	case WatchHTTP:
		return "http"
	case WatchExists:
		return "exists"
	case WatchLaunchAgent:
		return "launchagent"
	}
	return "unknown"
}

// DefaultRunTimeout is how long a run watch may take when it does not say.
const DefaultRunTimeout = time.Minute

// Watch is one polled source. Its results bind under its name in expressions.
type Watch struct {
	Name   string
	Kind   WatchKind
	Run    []string
	HTTP   string
	Exists string
	Label  string // WatchLaunchAgent: the launchd label
	Plist  string // WatchLaunchAgent: the LaunchAgents file, defaulted from Label
	JSON   bool
	Shape  *Type
	// Timeout is how long a run watch may take before it is stopped.
	Timeout time.Duration
	// Scope is the use this watch belongs to, or "" for the file's own.
	Scope string
}

// rawWatch keeps each value as its node, since which keys are written decides
// the kind: decoded, one written empty, null or false reads as one left out.
type rawWatch struct {
	Run         yaml.Node `yaml:"run"`
	HTTP        yaml.Node `yaml:"http"`
	Exists      yaml.Node `yaml:"exists"`
	LaunchAgent yaml.Node `yaml:"launchagent"`
	Plist       yaml.Node `yaml:"plist"`
	Timeout     yaml.Node `yaml:"timeout"`
	JSON        yaml.Node `yaml:"json"`
	Shape       yaml.Node `yaml:"shape"`
}

func Parse(n *yaml.Node) ([]Watch, error) {
	if n == nil || n.Kind == 0 {
		return nil, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("watch: want a mapping of names to watches")
	}
	var out []Watch
	for i := 0; i+1 < len(n.Content); i += 2 {
		name := n.Content[i].Value
		var raw rawWatch
		if err := node.Strict(n.Content[i+1], &raw, "watch."+name); err != nil {
			return nil, err
		}
		w, err := watchFromRaw(name, raw)
		if err != nil {
			return nil, err
		}
		if raw.Shape.Kind != 0 {
			t, err := parseType(&raw.Shape, "watch."+name+".shape")
			if err != nil {
				return nil, err
			}
			w.Shape = t
		}
		out = append(out, w)
	}
	return out, nil
}

func watchFromRaw(name string, raw rawWatch) (Watch, error) {
	path := "watch." + name
	w := Watch{Name: name}
	var kinds []string
	for _, k := range []struct {
		kind WatchKind
		n    *yaml.Node
	}{{WatchRun, &raw.Run}, {WatchHTTP, &raw.HTTP}, {WatchExists, &raw.Exists}, {WatchLaunchAgent, &raw.LaunchAgent}} {
		if written(k.n) {
			kinds = append(kinds, k.kind.String())
			w.Kind = k.kind
		}
	}
	switch {
	case written(&raw.Plist) && !written(&raw.LaunchAgent):
		return w, fmt.Errorf("%s: plist says where a launchagent watch reads its file, so it needs launchagent:", path)
	case written(&raw.Timeout) && !written(&raw.Run):
		return w, fmt.Errorf("%s: timeout bounds a run watch, so it needs run:", path)
	case len(kinds) == 0:
		return w, fmt.Errorf("%s: needs one of run, http, exists or launchagent", path)
	case len(kinds) > 1:
		return w, fmt.Errorf("%s: has %v; a watch takes exactly one of run, http, exists or launchagent", path, kinds)
	case written(&raw.JSON) && w.Kind == WatchExists:
		return w, fmt.Errorf("%s: json has no meaning on an exists watch, which only binds .ok", path)
	case written(&raw.JSON) && w.Kind == WatchLaunchAgent:
		return w, fmt.Errorf("%s: json has no meaning on a launchagent watch; it binds the fields launchd reports, not decoded output", path)
	}

	var err error
	if w.JSON, err = node.Bool(&raw.JSON, path+".json"); err != nil {
		return w, err
	}
	switch w.Kind {
	case WatchRun:
		if w.Run, err = node.Strings(&raw.Run, path+".run"); err != nil {
			return w, err
		}
		w.Timeout, err = runTimeout(&raw.Timeout, path+".timeout")
	case WatchHTTP:
		w.HTTP, err = text(&raw.HTTP, path+".http")
	case WatchExists:
		w.Exists, err = text(&raw.Exists, path+".exists")
	case WatchLaunchAgent:
		if w.Label, err = text(&raw.LaunchAgent, path+".launchagent"); err != nil {
			return w, err
		}
		w.Plist = "~/Library/LaunchAgents/" + w.Label + ".plist"
		if written(&raw.Plist) {
			w.Plist, err = text(&raw.Plist, path+".plist")
		}
	}
	return w, err
}

// written reports whether the file has the key n was read from, whatever it holds.
func written(n *yaml.Node) bool { return n.Kind != 0 }

// text reads a string that has to say something.
func text(n *yaml.Node, path string) (string, error) {
	if node.IsBlank(n) {
		return "", fmt.Errorf("%s: empty; give it a value or leave the key out", path)
	}
	return node.String(n, path)
}

// runTimeout is the timeout n holds, or the default for one left out.
func runTimeout(n *yaml.Node, path string) (time.Duration, error) {
	if !written(n) {
		return DefaultRunTimeout, nil
	}
	s, err := text(n, path)
	if err != nil {
		return 0, err
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", path, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s: must be positive, got %v", path, d)
	}
	return d, nil
}

// Key names a watch across the file and its uses: its name, or use.name. It is
// what a preview state writes a use's watch under.
func (w Watch) Key() string {
	if w.Scope == "" {
		return w.Name
	}
	return w.Scope + "." + w.Name
}

package watch

import (
	"fmt"
	"strings"

	"github.com/orochi235/perch/v2/internal/spec/node"
)

func AgentNames(prefix string, watches []Watch) []string {
	var out []string
	for _, w := range watches {
		if w.Kind == WatchLaunchAgent {
			out = append(out, prefix+w.Name)
		}
	}
	return out
}

// AgentIn refuses anything but a launchagent watch: the label and the
// plist path both come from it, so there is nothing to act on without one.
// prefix is what the author wrote before the watch's name: "", "<use>." or "self.".
func AgentIn(prefix, name string, watches []Watch, where string) (Watch, error) {
	for _, w := range watches {
		if w.Name != name {
			continue
		}
		if w.Kind != WatchLaunchAgent {
			return Watch{}, fmt.Errorf("%q is %s watch; agent: acts on a launchagent watch, which is where the label and the plist come from", prefix+name, node.WithArticle(w.Kind.String()))
		}
		return w, nil
	}
	agents := AgentNames(prefix, watches)
	if len(agents) == 0 {
		return Watch{}, fmt.Errorf("no watch named %q, and %s declares no launchagent watch", prefix+name, where)
	}
	return Watch{}, fmt.Errorf("no watch named %q; the launchagent watches are %s", prefix+name, strings.Join(agents, ", "))
}

// Validate checks one watch on its own.
func (w Watch) Validate() error {
	path := "watch." + w.Name
	if err := node.CheckName("watch", path, w.Name); err != nil {
		return err
	}
	if err := node.CheckBound(path, w.Name, "watch"); err != nil {
		return err
	}
	if w.Kind == WatchRun && len(w.Run) == 0 {
		return fmt.Errorf("%s.run: empty; run takes the argv of a command", path)
	}
	if w.Kind == WatchHTTP {
		if err := node.CheckHTTPURL(path+".http", w.HTTP); err != nil {
			return err
		}
	}
	if w.Kind == WatchExists && w.JSON {
		return fmt.Errorf("%s: json has no meaning on an exists watch, which only binds .ok", path)
	}
	if w.Kind == WatchLaunchAgent {
		if w.JSON {
			return fmt.Errorf("%s: json has no meaning on a launchagent watch; it binds the fields launchd reports, not decoded output", path)
		}
		if err := node.CheckLabel(path, w.Label); err != nil {
			return err
		}
	}
	if w.Shape != nil && !w.JSON {
		return fmt.Errorf("%s: shape describes decoded JSON, so it needs json: true", path)
	}
	if w.Shape != nil {
		if err := validateType(w.Shape, path+".shape"); err != nil {
			return err
		}
	}
	return nil
}

// validateType checks that every field a shape declares can be both selected in
// an expression and declared in the emitted source.
func validateType(t *Type, path string) error {
	switch t.Kind {
	case TypeList:
		return validateType(t.Elem, path+"[]")
	case TypeObject:
		for _, f := range t.Fields {
			if err := node.CheckName("field", path, f.Name); err != nil {
				return err
			}
			if f.Name == "self" {
				return fmt.Errorf("%s: a field named self cannot be reached; Swift reads .self as the value itself", path)
			}
			if err := validateType(f.Type, path+"."+f.Name); err != nil {
				return err
			}
		}
	}
	return nil
}

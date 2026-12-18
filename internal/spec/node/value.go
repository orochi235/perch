package node

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// ValueAt is the value written under key in mapping n, or nil when the key is
// left out, which a decoded "" cannot tell from a blank one.
func ValueAt(n *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// IsBlank reports a value written with nothing in it: null, or only whitespace.
func IsBlank(n *yaml.Node) bool {
	return n != nil && (IsNull(n) || n.Kind == yaml.ScalarNode && strings.TrimSpace(n.Value) == "")
}

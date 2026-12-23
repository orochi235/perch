package node

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// IsBlank reports a value written with nothing in it: null, or only whitespace.
func IsBlank(n *yaml.Node) bool {
	return n != nil && (IsNull(n) || n.Kind == yaml.ScalarNode && strings.TrimSpace(n.Value) == "")
}

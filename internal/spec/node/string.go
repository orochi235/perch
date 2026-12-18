package node

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// String reads a string field, or "" for one left out. Decoding into a Go
// string would also take an unquoted 123 or true, which the schema refuses.
func String(n *yaml.Node, path string) (string, error) {
	if n.Kind == yaml.AliasNode {
		n = n.Alias
	}
	if n.Kind == 0 || IsNull(n) {
		return "", nil
	}
	switch tag := n.ShortTag(); tag {
	case "!!int", "!!float", "!!bool":
		return "", fmt.Errorf("%s: want a string, got %s; quote it: %q", path, yamlTags[tag[2:]], n.Value)
	case "!!seq", "!!map":
		return "", fmt.Errorf("%s: want a string, got %s", path, yamlTags[tag[2:]])
	}
	var s string
	if err := n.Decode(&s); err != nil {
		return "", fmt.Errorf("%s: %s", path, readable(err))
	}
	return s, nil
}

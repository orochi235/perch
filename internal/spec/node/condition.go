package node

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Condition reads a when:, or "" for one left out, which always holds. One
// written with nothing in it is refused: read as left out, a cleared expression
// would turn its rule into one that always applies.
func Condition(n *yaml.Node, path string) (string, error) {
	switch {
	case n.Kind == 0:
		return "", nil
	case n.Kind != yaml.ScalarNode:
		return "", fmt.Errorf("%s: want a condition as a string", path)
	case IsNull(n) || n.Value == "":
		return "", fmt.Errorf("%s: empty; write a condition, or leave the key out to match always", path)
	}
	return n.Value, nil
}

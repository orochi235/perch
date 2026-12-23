package node

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Condition reads a when:, or "" for one left out, which always holds.
func Condition(n *yaml.Node, path string) (string, error) {
	return Expression(n, path, "a condition", "leave the key out to match always")
}

// Expression reads a key that holds a CEL expression, or "" for one left out.
// One written with nothing in it is refused: read as left out, a cleared
// expression would turn a when: into one that always applies, or an each: into
// a single row. what names the expression, and instead is what else an author
// can do.
func Expression(n *yaml.Node, path, what, instead string) (string, error) {
	switch {
	case n.Kind == 0:
		return "", nil
	case n.Kind != yaml.ScalarNode:
		return "", fmt.Errorf("%s: want %s as a string", path, what)
	case IsBlank(n):
		return "", fmt.Errorf("%s: empty; write %s, or %s", path, what, instead)
	}
	return n.Value, nil
}

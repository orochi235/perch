package node

import (
	"fmt"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Condition reads a when:, or "" for one left out, which always holds. One
// written with nothing in it is refused: read as left out, a cleared expression
// would turn its rule into one that always applies.
func Condition(n *yaml.Node, path string) (string, error) {
	if n.Kind == 0 {
		return "", nil
	}
	return condition(n, path, "leave the key out to match always")
}

// Switch reads a condition that may also be a YAML true or false, or "" for one
// left out. It gives a boolean in CEL's spelling, whichever YAML's was.
func Switch(n *yaml.Node, path, orElse string) (string, error) {
	if n.Kind == 0 {
		return "", nil
	}
	if n.ShortTag() == "!!bool" {
		b, err := Bool(n, path)
		return strconv.FormatBool(b), err
	}
	return condition(n, path, orElse)
}

// StateCondition reads the condition that reaches a state, or "" for the
// fallback's null.
func StateCondition(n *yaml.Node, path string) (string, error) {
	if IsNull(n) {
		return "", nil
	}
	return condition(n, path, "nothing at all to make it the fallback")
}

// condition reads the text of n; orElse is what to do instead of writing one.
func condition(n *yaml.Node, path, orElse string) (string, error) {
	if n.Kind != yaml.ScalarNode {
		return "", fmt.Errorf("%s: want a condition as a string, or %s", path, orElse)
	}
	if IsBlank(n) {
		return "", fmt.Errorf("%s: empty; write a condition, or %s", path, orElse)
	}
	return String(n, path)
}

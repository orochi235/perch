package node

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// Condition reads a when:, or "" for one left out, which always holds.
func Condition(n *yaml.Node, path string) (string, error) {
	if n.Kind == 0 {
		return "", nil
	}
	return condition(n, path, "leave the key out to match always")
}

// StateCondition reads the condition that reaches a state, or "" for the
// fallback's null.
func StateCondition(n *yaml.Node, path string) (string, error) {
	if IsNull(n) {
		return "", nil
	}
	return condition(n, path, "nothing at all to make it the fallback")
}

// Expression reads a key that holds a CEL expression, or "" for one left out.
// Unlike a when:, it may be a bare true or false. what names the expression,
// and orElse is what to do instead of writing one.
func Expression(n *yaml.Node, path, what, orElse string) (string, error) {
	if n.Kind == 0 {
		return "", nil
	}
	if err := checkWritten(n, path, what, orElse); err != nil {
		return "", err
	}
	return n.Value, nil
}

// condition reads the text of n; orElse is what to do instead of writing one.
func condition(n *yaml.Node, path, orElse string) (string, error) {
	if err := checkWritten(n, path, "a condition", orElse); err != nil {
		return "", err
	}
	return String(n, path)
}

// checkWritten refuses an expression written with nothing in it: read as left
// out, a cleared expression would turn a when: into one that always applies, or
// an each: into a single row.
func checkWritten(n *yaml.Node, path, what, orElse string) error {
	if n.Kind != yaml.ScalarNode {
		return fmt.Errorf("%s: want %s as a string, or %s", path, what, orElse)
	}
	if IsBlank(n) {
		return fmt.Errorf("%s: empty; write %s, or %s", path, what, orElse)
	}
	return nil
}

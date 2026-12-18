package node

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Number keeps a number as written: a literal is checked here, and an
// expression is lowered as a number where the menu is built. A literal means
// the same quoted or not. With zeroIsUnset, 0 or less is taken too, as leaving
// the number out.
func Number(n *yaml.Node, path string, lo, hi float64, zeroIsUnset bool, what string) (string, error) {
	if n.Kind == 0 {
		return "", nil
	}
	if n.Kind != yaml.ScalarNode || strings.TrimSpace(n.Value) == "" {
		return "", fmt.Errorf("%s: want %s, or a CEL expression giving one", path, what)
	}
	if v, err := strconv.ParseFloat(strings.TrimSpace(n.Value), 64); err == nil {
		if err := Finite(path, v); err != nil {
			return "", err
		}
		if (v < lo || v > hi) && !(zeroIsUnset && v <= 0) {
			return "", fmt.Errorf("%s: %v is outside %v to %v", path, v, lo, hi)
		}
	}
	return n.Value, nil
}

// Finite refuses NaN and the infinities ahead of a range check, which NaN
// passes: every comparison with it is false.
func Finite(path string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s: want a finite number, got %v", path, v)
	}
	return nil
}

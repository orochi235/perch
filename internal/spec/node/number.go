package node

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Number keeps a number as CEL source: a literal is checked here, and an
// expression is lowered as a number where the menu is built. With
// zeroIsUnset, 0 or less is taken too, as leaving the number out.
func Number(n *yaml.Node, path string, lo, hi float64, zeroIsUnset bool, what string) (string, error) {
	if n.Kind == 0 {
		return "", nil
	}
	if n.Kind != yaml.ScalarNode || strings.TrimSpace(n.Value) == "" {
		return "", fmt.Errorf("%s: want %s, or a CEL expression giving one", path, what)
	}
	v, src, ok := ScalarNumber(n)
	if ok {
		if err := Finite(path, v); err != nil {
			return "", err
		}
		if (v < lo || v > hi) && !(zeroIsUnset && v <= 0) {
			return "", fmt.Errorf("%s: %v is outside %v to %v", path, v, lo, hi)
		}
	}
	return src, nil
}

// ScalarNumber is the number a scalar writes out, and CEL source for it. An
// unquoted number is the one YAML reads, in spellings CEL lacks or takes for
// another number: 0b1010, 0o12, 012. Text is CEL already, but for a literal
// in a spelling CEL lacks, '+12', which is written out in one it has; ok is
// false for text that has to be evaluated.
func ScalarNumber(n *yaml.Node) (v float64, src string, ok bool) {
	if tag := n.ShortTag(); (tag == "!!int" || tag == "!!float") && n.Decode(&v) == nil {
		if c, ok := celNumber(n.Value); ok && c == v {
			return v, n.Value, true
		}
		return v, strconv.FormatFloat(v, 'g', -1, 64), true
	}
	v, ok = literalNumber(n.Value)
	if ok {
		if _, err := ParseCEL(n.Value); err != nil {
			return v, strconv.FormatFloat(v, 'g', -1, 64), true
		}
	}
	return v, n.Value, ok
}

// Finite refuses NaN and the infinities ahead of a range check, which NaN
// passes: every comparison with it is false.
func Finite(path string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s: want a finite number, got %v", path, v)
	}
	return nil
}

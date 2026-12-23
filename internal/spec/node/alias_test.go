package node

import (
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The budget is for what aliases expand to, so a long document that has none,
// a generated request body say, is not refused for its length.
func TestOnlyExpansionCountsAgainstTheAliasBudget(t *testing.T) {
	x := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "x"}
	long := &yaml.Node{Kind: yaml.SequenceNode, Anchor: "long", Content: slices.Repeat([]*yaml.Node{x}, aliasBudget+1)}
	if _, err := ResolveAliases(long); err != nil {
		t.Errorf("a long document with no aliases: %v", err)
	}
	twice := &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{long, {Kind: yaml.AliasNode, Value: "long", Alias: long}}}
	if _, err := ResolveAliases(twice); err == nil || !strings.Contains(err.Error(), "aliases expand to more than") {
		t.Errorf("an alias past the budget: err = %v", err)
	}
}

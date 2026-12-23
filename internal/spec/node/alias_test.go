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

func TestAMergeOfAnythingButMappingsIsRefused(t *testing.T) {
	for _, src := range []string{"a: {<<: 3}", "a: {<<: ~}", "a: {<<: [{x: 1}, 3]}", "a: {<<: [[{x: 1}]]}"} {
		if _, err := Document([]byte(src)); err == nil || !strings.Contains(err.Error(), "a: << merges a mapping or a list of mappings") {
			t.Errorf("%s: err = %v", src, err)
		}
	}
}

// A shape's fields keep the order the document gives them.
func TestMergedKeysFollowTheWrittenOnes(t *testing.T) {
	n, err := Document([]byte("{<<: [{a: 1, b: 1}, {b: 2, c: 2}], z: 0, a: 0}"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range n.Content {
		got = append(got, c.Value)
	}
	if want := "z 0 a 0 b 1 c 2"; strings.Join(got, " ") != want {
		t.Errorf("got %v, want %s", got, want)
	}
}

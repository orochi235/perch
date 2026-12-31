package celswift

import (
	"slices"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec"
)

// What an action reads besides query is each largest part of a hole without it,
// whichever branch it is in, once, and never a literal.
func TestInputsAreWhatAnActionReadsBesidesQuery(t *testing.T) {
	str := &spec.Type{Kind: spec.TypeString}
	row := obj(field("a", spec.TypeString), field("b", spec.TypeString), field("n", spec.TypeInt), field("any", spec.TypeAny),
		spec.Field{Name: "tags", Type: &spec.Type{Kind: spec.TypeList, Elem: str}})
	for src, want := range map[string][]string{
		"find {{query}} {{'x'}}":                     nil,
		"{{it.a}} {{query}} {{it.a}}":                {"it1.a"},
		"{{query.size() > 5 ? it.a : it.b}}":         {"it1.a", "it1.b"},
		"{{it.n > 2 && query == it.a ? 'x' : it.b}}": {"String((it1.n > 2))", "it1.a", "it1.b"},
		"{{query in it.tags}}":                       {"Reuse.text(it1.tags)"},
		"{{it.any[query].name}}":                     {"Reuse.text(it1.any)"},
		"{{it.a.startsWith(query)}}":                 {"it1.a"},
	} {
		var in Inputs
		e := (&Env{}).WithEach(row, "it1").WithQuery("query2").WithInputs(&in)
		if _, err := e.LowerTemplate(src); err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if !slices.Equal(in.Exprs(), want) {
			t.Errorf("%s reads %q, want %q", src, in.Exprs(), want)
		}
	}
	var in Inputs
	e := (&Env{}).WithEach(row, "it1").WithQuery("query2").WithInputs(&in)
	if _, _, err := e.LowerJSON(`{"{{it.a}}":["{{query}}",{"k":"{{it.b}}"}]}`); err != nil {
		t.Fatal(err)
	}
	if want := []string{"it1.a", "it1.b"}; !slices.Equal(in.Exprs(), want) {
		t.Errorf("a body reads %q, want %q", in.Exprs(), want)
	}
}

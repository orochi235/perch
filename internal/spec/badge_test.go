package spec

import (
	"reflect"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec/look"
)

const badgeHead = "app: {name: onto, id: dev.onto.menubar, icon: circle, interval: 1s}\n"

func TestBadgesTakeAListOrAnExpression(t *testing.T) {
	s := parse(t, badgeHead+"menu:\n"+
		"  - {text: a, badges: [{text: '{{x}}', bg: teal}, {text: beta, fg: '#000000', bg: '{{y}}', at: start}]}\n"+
		"  - {text: b, badges: it.badges}\n"+
		"  - {text: Quit, quit: true}\n")
	want := []look.Badge{{Text: "{{x}}", BG: "teal", At: look.BadgeEnd}, {Text: "beta", FG: "#000000", BG: "{{y}}", At: look.BadgeStart}}
	if got := s.Menu[0].Badges.List; !reflect.DeepEqual(got, want) {
		t.Errorf("list = %+v", got)
	}
	if got := s.Menu[1].Badges; got.Expr != "it.badges" || got.List != nil {
		t.Errorf("expr = %+v", got)
	}
}

func TestBadgesRefuseWhatTheyCannotDraw(t *testing.T) {
	for name, c := range map[string]struct{ item, want string }{
		"only breaks": {`{text: a, badges: [{text: "\n"}]}`, "menu[0].badges[0]: text: is only line breaks"},
		"nothing":     {"{text: a, badges: [{bg: teal}]}", "menu[0].badges[0]: needs text:, symbol:, or both"},
		"line breaks": {`{badges: [{text: "\r\n\n"}]}`, "menu[0].badges[0]: text: is only line breaks"},
		"bad color":   {"{text: a, badges: [{text: x, bg: chartreuse}]}", "menu[0].badges[0].bg"},
		"alpha":       {"{text: a, badges: [{text: x, bg: '#ff000080'}]}", "menu[0].badges[0].bg"},
		"plain text":  {"{text: a, badges: [{text: x, plain: yes please}]}", "menu[0].badges[0].plain: want true, false, or a condition in one {{ }} hole, got \"yes please\""},
		"plain holes": {"{text: a, badges: [{text: x, plain: '{{a}}{{b}}'}]}", "menu[0].badges[0].plain: want true, false, or a condition in one {{ }} hole, got \"{{a}}{{b}}\""},
		"bad side":    {"{text: a, badges: [{text: x, at: middle}]}", "neither start nor end"},
		"unknown key": {"{text: a, badges: [{text: x, color: red}]}", "color"},
		"template":    {"{text: a, badges: '{{it.badges}}'}", "takes no {{ }}"},
		"mapping":     {"{text: a, badges: {text: x}}", "want a list"},
		"null":        {"{text: a, badges: null}", "menu[0].badges: want a list of badges"},
		"boolean":     {"{text: a, badges: true}", "menu[0].badges: want a string, got true or false"},
		"field item":  {"{field: Search, open: 'https://x/?q={{query}}', badges: [{text: x}]}", "takes no badges"},
	} {
		_, err := Parse([]byte(badgeHead + "menu: [" + c.item + ", {text: Quit, quit: true}]\n"))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

func TestAnItemCanBeOnlyBadges(t *testing.T) {
	s := parse(t, badgeHead+"menu:\n  - {icon: folder, badges: [{text: perch, fg: '#000000', bg: teal}]}\n  - {text: Quit, quit: true}\n")
	if got := s.Menu[0]; got.Text != "" || len(got.Badges.List) != 1 {
		t.Errorf("item = %+v", got)
	}
}

func TestABadgeCanBeOnlyASymbol(t *testing.T) {
	s := parse(t, badgeHead+"menu:\n  - {text: a, badges: [{symbol: '{{x}}', bg: teal}]}\n  - {text: Quit, quit: true}\n")
	if got := s.Menu[0].Badges.List[0]; got.Symbol != "{{x}}" || got.Text != "" {
		t.Errorf("badge = %+v", got)
	}
}

func TestAPlainBadgeTakesNoBackground(t *testing.T) {
	s := parse(t, badgeHead+"menu:\n  - {text: a, badges: [{text: '74915', plain: true}]}\n  - {text: Quit, quit: true}\n")
	if b := s.Menu[0].Badges.List[0]; b.Plain != "true" || b.At != look.BadgeEnd {
		t.Errorf("badge = %+v", b)
	}
	_, err := Parse([]byte(badgeHead + "menu: [{text: a, badges: [{text: x, plain: true, bg: teal}]}, {text: Quit, quit: true}]\n"))
	if err == nil || !strings.Contains(err.Error(), "no pill to fill") {
		t.Errorf("err = %v", err)
	}
	s = parse(t, badgeHead+"menu: [{text: a, badges: [{text: x, plain: '{{true}}', bg: teal}]}]\n")
	if b := s.Menu[0].Badges.List[0]; b.Plain != "true" || b.BG != "teal" {
		t.Errorf("a condition beside a bg = %+v", b)
	}
}

func TestABadgesSideAndPlainTakeHoles(t *testing.T) {
	s := parse(t, badgeHead+"menu:\n  - {text: a, badges: [{text: x, at: '{{it.side}}', plain: '{{ it.bare }}', bg: teal}]}\n  - {text: Quit, quit: true}\n")
	want := look.Badge{Text: "x", BG: "teal", At: "{{it.side}}", Plain: "it.bare"}
	if got := s.Menu[0].Badges.List[0]; got != want {
		t.Errorf("badge = %+v, want %+v", got, want)
	}
	_, err := Parse([]byte(badgeHead + "menu: [{text: a, badges: [{text: x, plain: it.bare}]}]\n"))
	if err == nil || !strings.Contains(err.Error(), "menu[0].badges[0].plain: want true, false, or a condition in one {{ }} hole") {
		t.Errorf("err = %v", err)
	}
}

func TestABadgeTakesHolesInItsSideAndPlain(t *testing.T) {
	s := parse(t, badgeHead+"menu:\n  - {text: a, badges: [{text: x, at: \"{{it.urgent ? 'start' : 'end'}}\", plain: '{{it.compact}}', bg: teal}]}\n")
	want := look.Badge{Text: "x", BG: "teal", At: "{{it.urgent ? 'start' : 'end'}}", Plain: "it.compact"}
	if got := s.Menu[0].Badges.List[0]; got != want {
		t.Errorf("badge = %+v", got)
	}
}

func TestABadgesExpressionMayQuoteBraces(t *testing.T) {
	s := parse(t, badgeHead+"menu: [{text: a, badges: \"source.data['{{']\"}]\n")
	if got := s.Menu[0].Badges.Expr; got != "source.data['{{']" {
		t.Errorf("badges expression = %q", got)
	}
}

func TestABadgeReadsKeysMergedIn(t *testing.T) {
	s := parse(t, badgeHead+"menu: [{text: a, badges: [{<<: {symbol: bolt, at: start, bg: teal}, text: Ready, bg: \"\"}]}]\n")
	want := look.Badge{Text: "Ready", Symbol: "bolt", At: look.BadgeStart}
	if got := s.Menu[0].Badges.List[0]; got != want {
		t.Errorf("badge = %+v, want %+v", got, want)
	}
}

func TestABadgeRefusesAValueOfTheWrongType(t *testing.T) {
	for badge, want := range map[string]string{
		`{text: 8080}`:                           `.text: want a string, got a number; quote it: "8080"`,
		`{<<: {text: 8080}}`:                     `.text: want a string, got a number`,
		`{text: null, symbol: bolt}`:             `.text: want a string, got nothing`,
		`{text: x, symbol: }`:                    `.symbol: want a string, got nothing`,
		`{<<: {symbol: false}}`:                  `.symbol: want a string, got true or false`,
		`{text: x, fg: null}`:                    `.fg: want a string, got nothing`,
		`{text: x, <<: {bg: 123456}}`:            `.bg: want a string, got a number`,
		`{<<: {at: ""}, text: Ready}`:            `.at: blank`,
		`{text: x, at: true}`:                    `.at: want a string, got true or false`,
		`{text: x, plain: null}`:                 `.plain: want true, false, or a condition in one {{ }} hole, got nothing`,
		`{<<: {plain: }, text: x}`:               `.plain: want true, false, or a condition in one {{ }} hole, got nothing`,
		`{text: x, plain: "yes"}`:                `.plain: want true, false, or a condition in one {{ }} hole, got "yes"`,
		`{text: x, plain: "true"}`:               `.plain: want true, false, or a condition in one {{ }} hole, got "true"`,
		`{<<: {plain: true, bg: teal}, text: x}`: `.bg: a plain: badge is a run of text`,
	} {
		_, err := Parse([]byte(badgeHead + "menu: [{text: a, badges: [" + badge + "]}]\n"))
		if err == nil || !strings.Contains(err.Error(), "menu[0].badges[0]"+want) {
			t.Errorf("%s: err = %v, want %q", badge, err, want)
		}
	}
}

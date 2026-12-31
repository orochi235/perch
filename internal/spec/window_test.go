package spec

import (
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/spec/menu"
)

const windowDoc = `
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
window:
  url: http://localhost:4747/
  title: reviewplex
  size: [1280, 860]
  zoom: {min: 0.5, max: 2.0, step: 0.1}
menu:
  - {text: Open, window: open}
  - {text: Quit, quit: true}
`

func TestWindowParses(t *testing.T) {
	s, err := Parse([]byte(windowDoc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	w := s.Window
	if w == nil {
		t.Fatal("Window is nil")
	}
	if w.URL != "http://localhost:4747/" || w.Title != "reviewplex" {
		t.Errorf("url/title = %q/%q", w.URL, w.Title)
	}
	if w.Width != 1280 || w.Height != 860 {
		t.Errorf("size = %dx%d, want 1280x860", w.Width, w.Height)
	}
	if w.Zoom == nil || w.Zoom.Min != 0.5 || w.Zoom.Max != 2.0 || w.Zoom.Step != 0.1 {
		t.Errorf("zoom = %+v", w.Zoom)
	}
	if s.Menu[0].Action.Kind != ActionWindow || s.Menu[0].Action.Window != menu.WindowOpen {
		t.Errorf("action = %v/%v", s.Menu[0].Action.Kind, s.Menu[0].Action.Window)
	}
}

func TestWindowDefaults(t *testing.T) {
	s, err := Parse([]byte(`
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
window: {url: "http://localhost:1/"}
menu:
  - {text: Open, window: open}
`))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if s.Window.Title != "w" {
		t.Errorf("title = %q, want the app name", s.Window.Title)
	}
	if s.Window.Width != 1024 || s.Window.Height != 768 {
		t.Errorf("size = %dx%d, want the 1024x768 default", s.Window.Width, s.Window.Height)
	}
	if s.Window.Zoom != nil {
		t.Error("zoom is on without being asked for")
	}
}

func TestAWindowTitleMayBeBlank(t *testing.T) {
	s, err := Parse([]byte("app: {name: w, id: dev.example.w, icon: gear, interval: 5s}\nwindow: {url: \"http://x/\", title: \"\"}\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if s.Window.Title != "" {
		t.Errorf("title = %q, want it blank as written", s.Window.Title)
	}
}

func TestWindowRefusals(t *testing.T) {
	cases := map[string]string{
		"no url":            "window: {title: w}",
		"not a url":         `window: {url: "not a url"}`,
		"port too high":     `window: {url: "http://x:74747/"}`,
		"size of one":       `window: {url: "http://x/", size: [800]}`,
		"size of three":     `window: {url: "http://x/", size: [800, 600, 400]}`,
		"empty size":        `window: {url: "http://x/", size: []}`,
		"blank size":        `window: {url: "http://x/", size: }`,
		"fractional size":   `window: {url: "http://x/", size: [1280.5, 860]}`,
		"zero size":         `window: {url: "http://x/", size: [0, 600]}`,
		"hole in url":       `window: {url: "http://x/{{w.page}}"}`,
		"hole in title":     `window: {url: "http://x/", title: "{{w.name}}"}`,
		"zoom min over max": `window: {url: "http://x/", zoom: {min: 2.0, max: 0.5, step: 0.1}}`,
		"zoom min over 1":   `window: {url: "http://x/", zoom: {min: 1.25, max: 2.0, step: 0.1}}`,
		"zoom max under 1":  `window: {url: "http://x/", zoom: {min: 0.5, max: 0.9, step: 0.1}}`,
		"zoom step zero":    `window: {url: "http://x/", zoom: {min: 0.5, max: 2.0, step: 0}}`,
		"unknown key":       `window: {url: "http://x/", widht: 10}`,
		"zoom min nan":      `window: {url: "http://x/", zoom: {min: .nan, max: 2.0, step: 0.1}}`,
		"zoom max inf":      `window: {url: "http://x/", zoom: {min: 0.5, max: .inf, step: 0.1}}`,
		"zoom step -inf":    `window: {url: "http://x/", zoom: {min: 0.5, max: 2.0, step: -.inf}}`,
	}
	for name, block := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(
				"app: {name: w, id: dev.example.w, icon: gear, interval: 5s}\n" + block + "\n"))
			if err == nil {
				t.Fatal("accepted; want a refusal")
			}
		})
	}
}

func TestWindowActionNeedsTheBlock(t *testing.T) {
	_, err := Parse([]byte(`
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
menu:
  - {text: Open, window: open}
`))
	if err == nil {
		t.Fatal("accepted a window: action with no window: block")
	}
}

func TestWindowVerbRefused(t *testing.T) {
	_, err := Parse([]byte(`
app: {name: w, id: dev.example.w, icon: gear, interval: 5s}
window: {url: "http://x/"}
menu:
  - {text: Open, window: maximize}
`))
	if err == nil {
		t.Fatal("accepted an unknown window verb")
	}
}

func TestZoomMayStopAtActualSize(t *testing.T) {
	for _, zoom := range []string{"{min: 1, max: 2, step: 0.1}", "{min: 0.5, max: 1, step: 0.1}"} {
		if _, err := Parse([]byte("app: {name: w, id: dev.example.w, icon: gear, interval: 5s}\nwindow: {url: \"http://x/\", zoom: " + zoom + "}\n")); err != nil {
			t.Errorf("%s: %v", zoom, err)
		}
	}
}

// The system hands a hotkey its keys before the window's menu sees them.
func TestAWindowRefusesAHotkeyItsMenuUses(t *testing.T) {
	parse := func(hotkey, window string) error {
		_, err := Parse([]byte("app: {name: w, id: dev.example.w, icon: gear, interval: 5s, hotkey: " + hotkey + "}\n" + window))
		return err
	}
	const plain, zoomed = "window: {url: \"http://x/\"}\n", "window: {url: \"http://x/\", zoom: {min: 0.5, max: 2, step: 0.1}}\n"
	for _, tc := range []struct{ hotkey, window, want string }{
		{"cmd+q", plain, "app.hotkey: cmd+q is Close Window"},
		{"opt+cmd+q", plain, "app.hotkey: opt+cmd+q is Quit"},
		{"cmd+shift+=", zoomed, "app.hotkey: shift+cmd+= is Zoom In"},
		{"cmd+shift+=", plain, ""},
		{"cmd+shift+q", plain, ""},
		{"cmd+q", "", ""},
	} {
		err := parse(tc.hotkey, tc.window)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%s with %q: got %v, want %q", tc.hotkey, tc.window, err, tc.want)
		}
	}
}

// The default title is the app's name, which is text whatever it holds.
func TestWindowRefusesAHoleInWhatIsWritten(t *testing.T) {
	const app = "app: {name: \"a {{b}}\", id: dev.a, icon: circle, interval: 1s}\n"
	for doc, want := range map[string]string{
		`window: {url: "http://x/?q={{w.out}}"}`:         "window.url: takes no {{ }} holes",
		`window: {url: "http://{{w.out}}/"}`:             "window.url: takes no {{ }} holes",
		`window: {url: "http://x/", title: "{{w.out}}"}`: "window.title: takes no {{ }} holes",
	} {
		if got := parseErr(t, app+doc+"\n"); !strings.Contains(got, want) {
			t.Errorf("%s: error = %q, want %q", doc, got, want)
		}
	}
	parse(t, app+"window: {url: \"http://x/\"}\n")
}

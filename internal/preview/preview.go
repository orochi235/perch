// Package preview runs an emitted app's own decisions against stated outcomes,
// so the docs site can show the menu a menubar.yaml builds without a menu bar.
// It compiles the Swift perch emits rather than evaluating anything itself: the
// runtime coerces loosely, and a second evaluator would disagree with the app
// exactly where a doc page is most worth reading — the failing states.
package preview

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/backend/swiftappkit"
	"github.com/orochi235/perch/v2/internal/proc"
	"github.com/orochi235/perch/v2/internal/spec"
)

// Icon is what the status item or a menu item draws: one of the two is set.
type Icon struct {
	Symbol string `json:"symbol,omitempty"`
	Asset  string `json:"asset,omitempty"`
	FG     string `json:"fg,omitempty"`
	BG     string `json:"bg,omitempty"`
}

// Badge is one pill beside a menu item's label; At is "start" or "end".
type Badge struct {
	Text   string `json:"text"`
	Symbol string `json:"symbol,omitempty"`
	FG     string `json:"fg,omitempty"`
	BG     string `json:"bg,omitempty"`
	At     string `json:"at"`
	Plain  bool   `json:"plain,omitempty"`
}

// Face is the status item itself.
type Face struct {
	Icon  Icon   `json:"icon"`
	Tint  *Tint  `json:"tint,omitempty"`
	Dim   bool   `json:"dim"`
	Badge string `json:"badge"`
}

// Tint is the status item's color, with the words menubar.yaml uses for it.
type Tint struct {
	Color  string  `json:"color"`
	Alpha  float64 `json:"alpha"`
	Style  string  `json:"style"`
	Size   string  `json:"size"`
	Corner string  `json:"corner"`
	Wrap   string  `json:"wrap"`
	Menu   bool    `json:"menu"`
}

type Post struct {
	URL  string `json:"url"`
	Body string `json:"body"`
}

// Action is what activating an item does, with every expression already
// resolved against the state the frame was rendered for.
type Action struct {
	Run []string `json:"run,omitempty"`
	// Settings is how many strings of Run may set variables for its command.
	Settings int     `json:"settings,omitempty"`
	Open     *string `json:"open,omitempty"` // set on an open: action: its target, which may resolve to ""
	Post     *Post   `json:"post,omitempty"`
	Agent    *Agent  `json:"agent,omitempty"`
	Window   string  `json:"window,omitempty"` // the verb: open, close or reload
	Swift    bool    `json:"swift,omitempty"`  // hand-written Swift, which a frame cannot say more about
	Quit     bool    `json:"quit,omitempty"`
	// Refused is why the app alerts instead of doing it, or "".
	Refused string `json:"refused,omitempty"`
}

// Agent is an agent: action: what it does, and to which LaunchAgent.
type Agent struct {
	Label string `json:"label"`
	Verb  string `json:"verb"`
}

// Node is one menu entry. An item with no action is a label, which macOS draws
// disabled; one with items is a submenu.
type Node struct {
	Separator bool    `json:"separator,omitempty"`
	Title     string  `json:"title,omitempty"`
	Field     *string `json:"field,omitempty"` // set on a search field: its placeholder, which may be ""
	On        *bool   `json:"on,omitempty"`    // set on a toggle: whether it is checked
	Icon      *Icon   `json:"icon,omitempty"`
	Badges    []Badge `json:"badges,omitempty"`
	Size      float64 `json:"size,omitempty"` // the label's font size in points; 0 is the menu's own
	Weight    string  `json:"weight,omitempty"`
	Indent    int     `json:"indent,omitempty"`
	Enabled   *bool   `json:"enabled,omitempty"` // set only where enabled: overrides whether it acts
	Subtitle  string  `json:"subtitle,omitempty"`
	Key       string  `json:"key,omitempty"` // the shortcut as a menu prints it, ⌘R
	Header    bool    `json:"header,omitempty"`
	Action    *Action `json:"action,omitempty"`
	Items     []Node  `json:"items,omitempty"`
	Gutter    *bool   `json:"gutter,omitempty"` // false on a submenu drawn without its checkmark column
}

// Frame is what one state shows.
type Frame struct {
	State  string `json:"state"`
	Face   Face   `json:"face"`
	Menu   []Node `json:"menu"`
	Gutter *bool  `json:"gutter,omitempty"` // false where app.gutter drops the menu's checkmark column
}

// Sample is what one poll of one watch returned.
type Sample struct {
	Code      *int    `json:"code,omitempty"`
	Out       *string `json:"out,omitempty"`
	Err       *string `json:"err,omitempty"`
	Status    *int    `json:"status,omitempty"`
	Exists    *bool   `json:"exists,omitempty"`
	Installed *bool   `json:"installed,omitempty"`
	Loaded    *bool   `json:"loaded,omitempty"`
	Running   *bool   `json:"running,omitempty"`
	Enabled   *bool   `json:"enabled,omitempty"`
	Pid       *int    `json:"pid,omitempty"`
}

// State is one named set of outcomes, as a docs page states them. A watch it
// leaves out is one that never answered.
type State struct {
	Name    string            `json:"name"`
	Watches map[string]Sample `json:"watches"`
}

// ParseState reads the YAML of one state fence against the spec it belongs to.
func ParseState(name string, src []byte, s *spec.Spec) (State, error) {
	st := State{Name: name, Watches: map[string]Sample{}}
	doc, err := unmarshal(src)
	if err != nil {
		return st, fmt.Errorf("state %q: %w", name, err)
	}
	record := func(key string, w spec.Watch, v value) error {
		sample, err := parseSample(w, v)
		if err != nil {
			return fmt.Errorf("state %q: %s: %w", name, key, err)
		}
		st.Watches[w.Key()] = sample
		return nil
	}
	for _, entry := range doc {
		if u, ok := useNamed(s, entry.key); ok {
			if !entry.value.isMapping() {
				return st, fmt.Errorf("state %q: use %s: want a mapping of its watches (%s)", name, entry.key, joinOr(namesOf(u.Watches), "no watches"))
			}
			fields, err := entry.value.fields()
			if err != nil {
				return st, fmt.Errorf("state %q: use %s: %w", name, entry.key, err)
			}
			for _, f := range fields {
				w, ok := watchIn(u.Watches, f.key)
				if !ok {
					return st, fmt.Errorf("state %q: use %s: no watch named %q; it has %s", name, u.Name, f.key, joinOr(namesOf(u.Watches), "no watches"))
				}
				if err := record(u.Name+"."+f.key, w, f.value); err != nil {
					return st, err
				}
			}
			continue
		}
		if prefix, rest, ok := strings.Cut(entry.key, "."); ok && !strings.Contains(rest, ".") {
			if u, ok := useNamed(s, prefix); ok {
				if _, ok := watchIn(u.Watches, rest); ok {
					return st, fmt.Errorf("state %q: write %s as %s: {%s: …}", name, entry.key, prefix, rest)
				}
				return st, fmt.Errorf("state %q: use %s: no watch named %q; it has %s", name, u.Name, rest, joinOr(namesOf(u.Watches), "no watches"))
			}
		}
		w, ok := watchIn(s.Watches, entry.key)
		if !ok {
			return st, fmt.Errorf("state %q: no watch or use named %q; this file declares %s",
				name, entry.key, describeDeclared(s))
		}
		if err := record(entry.key, w, entry.value); err != nil {
			return st, err
		}
	}
	return st, nil
}

func watchIn(watches []spec.Watch, name string) (spec.Watch, bool) {
	for _, w := range watches {
		if w.Name == name {
			return w, true
		}
	}
	return spec.Watch{}, false
}

func useNamed(s *spec.Spec, name string) (spec.Use, bool) {
	for _, u := range s.Uses {
		if u.Name == name {
			return u, true
		}
	}
	return spec.Use{}, false
}

func namesOf(watches []spec.Watch) []string {
	out := make([]string, 0, len(watches))
	for _, w := range watches {
		out = append(out, w.Name)
	}
	return out
}

func useNames(s *spec.Spec) []string {
	out := make([]string, 0, len(s.Uses))
	for _, u := range s.Uses {
		out = append(out, u.Name)
	}
	return out
}

// joinOr lists names separated by ", ", or empty when there are none.
func joinOr(names []string, empty string) string {
	if len(names) == 0 {
		return empty
	}
	return strings.Join(names, ", ")
}

// describeDeclared lists what a state fence in this file may name, omitting
// whichever of watches and uses this file has none of.
func describeDeclared(s *spec.Spec) string {
	watches, uses := namesOf(s.Watches), useNames(s)
	switch {
	case len(watches) > 0 && len(uses) > 0:
		return fmt.Sprintf("watches %s and uses %s", strings.Join(watches, ", "), strings.Join(uses, ", "))
	case len(watches) > 0:
		return fmt.Sprintf("watches %s", strings.Join(watches, ", "))
	case len(uses) > 0:
		return fmt.Sprintf("uses %s", strings.Join(uses, ", "))
	default:
		return "no watches or uses"
	}
}

func parseSample(w spec.Watch, v value) (Sample, error) {
	var s Sample
	if w.Kind == spec.WatchExists {
		b, err := v.bool()
		if err != nil {
			return s, fmt.Errorf("an exists watch is stated as true or false")
		}
		s.Exists = &b
		return s, nil
	}
	keys := sampleKeys(w)
	if !v.isMapping() {
		return s, fmt.Errorf("want a mapping of %s", strings.Join(keys, ", "))
	}
	fields, err := v.fields()
	if err != nil {
		return s, err
	}
	for _, f := range fields {
		if !slices.Contains(keys, f.key) {
			return s, fmt.Errorf("a %s watch does not bind %q; it binds %s",
				w.Kind, f.key, strings.Join(keys, ", "))
		}
		switch f.key {
		case "out":
			out, err := f.value.output()
			if err != nil {
				return s, fmt.Errorf("out: %w", err)
			}
			s.Out = &out
		case "err":
			text, err := f.value.text()
			if err != nil {
				return s, fmt.Errorf("err: %w", err)
			}
			s.Err = &text
		case "code":
			n, err := f.value.number()
			if err != nil {
				return s, fmt.Errorf("code: %w", err)
			}
			s.Code = &n
		case "status":
			n, err := f.value.number()
			if err != nil {
				return s, fmt.Errorf("status: %w", err)
			}
			s.Status = &n
		case "installed":
			b, err := f.value.bool()
			if err != nil {
				return s, fmt.Errorf("installed: %w", err)
			}
			s.Installed = &b
		case "loaded":
			b, err := f.value.bool()
			if err != nil {
				return s, fmt.Errorf("loaded: %w", err)
			}
			s.Loaded = &b
		case "running":
			b, err := f.value.bool()
			if err != nil {
				return s, fmt.Errorf("running: %w", err)
			}
			s.Running = &b
		case "enabled":
			b, err := f.value.bool()
			if err != nil {
				return s, fmt.Errorf("enabled: %w", err)
			}
			s.Enabled = &b
		case "pid":
			n, err := f.value.number()
			if err != nil {
				return s, fmt.Errorf("pid: %w", err)
			}
			s.Pid = &n
		}
	}
	return s, s.check(w)
}

// check refuses a sample w's watcher could not report, so a page never shows a
// state the app is never in.
func (s Sample) check(w spec.Watch) error {
	switch w.Kind {
	case spec.WatchRun:
		if s.Code != nil && (*s.Code < -1 || *s.Code > 255) {
			return fmt.Errorf("code: %d is no exit status; a command's is 0 to 255, or -1 where it timed out or could not be run", *s.Code)
		}
	case spec.WatchHTTP:
		// Any three digits, since the watcher passes on whatever the server sent.
		if s.Status != nil && *s.Status != 0 && (*s.Status < 100 || *s.Status > 999) {
			return fmt.Errorf("status: %d is no HTTP status; a server's is 100 to 999, or 0 where none answered", *s.Status)
		}
	case spec.WatchLaunchAgent:
		return s.checkAgent()
	}
	return nil
}

// checkAgent refuses a LaunchAgent launchd could not report. What a state leaves
// out follows from what it says, so only two fields that disagree are wrong.
func (s Sample) checkAgent() error {
	running := s.Running != nil && *s.Running
	switch {
	case s.Pid != nil && *s.Pid < 0:
		return fmt.Errorf("pid: %d is no process; a stopped job's is 0", *s.Pid)
	case s.Pid != nil && *s.Pid > 0 && s.Running != nil && !running:
		return fmt.Errorf("pid: %d with running: false; a stopped job's pid is 0", *s.Pid)
	case s.Pid != nil && *s.Pid == 0 && running:
		return errors.New("pid: 0 with running: true; a running job has a pid")
	case s.Loaded != nil && !*s.Loaded && (running || s.Pid != nil && *s.Pid > 0):
		return errors.New("loaded: false for a running job; launchd holds every job it runs")
	}
	return nil
}

// sampleKeys are what a state may say about a watch of this kind. They are the
// fields the watcher fills in, less the ok the kind works out for itself.
func sampleKeys(w spec.Watch) []string {
	switch w.Kind {
	case spec.WatchHTTP:
		return []string{"status", "out"}
	case spec.WatchExists:
		return []string{"true or false"}
	case spec.WatchLaunchAgent:
		return []string{"installed", "loaded", "running", "enabled", "pid"}
	default:
		return []string{"code", "out", "err"}
	}
}

// Renderer runs previews. CacheDir, where set, keeps each compiled preview
// under the hash of the Swift it came from: a site is rebuilt far more often
// than its emitted Swift changes, and every compile is a swiftc run. The cache only
// saves those runs, so an entry that cannot run is compiled again. Every
// Render deletes those unused for keepUnused.
type Renderer struct {
	CacheDir string
}

// keepUnused is how long a compiled preview stays cached after its last use.
const keepUnused = 30 * 24 * time.Hour

// Render returns one frame per state, in the order given. Canceling ctx stops
// what it is compiling or running, and the cause is then the error.
func (r Renderer) Render(ctx context.Context, s *spec.Spec, states []State) ([]Frame, error) {
	files, err := swiftappkit.New().EmitPreview(s)
	if err != nil {
		return nil, err
	}
	in, err := encodeStates(states)
	if err != nil {
		return nil, err
	}
	entry := ""
	// Absolute, since exec looks for a bare name on PATH and not here. A directory
	// that cannot be found is one that cannot be cached in.
	if dir, err := filepath.Abs(r.CacheDir); r.CacheDir != "" && err == nil {
		entry = filepath.Join(dir, sourceHash(files))
		found := hit(entry)
		r.prune()
		if found {
			// Another build may have deleted it since, or it may have been built
			// for another machine, so one that cannot run is compiled again.
			if frames, err := run(ctx, entry, in); !cannotRun(err) {
				return frames, err
			}
		}
	}

	dir, err := os.MkdirTemp("", "perch-preview-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	bin, err := compile(ctx, files, dir)
	if err != nil {
		return nil, err
	}
	// A cache that cannot be written is no reason to fail a build.
	if entry != "" {
		_ = publish(bin, entry)
	}
	return run(ctx, bin, in)
}

// run gives a compiled preview its states and reads back the frames.
func run(ctx context.Context, bin string, in []byte) ([]Frame, error) {
	cmd := proc.Grouped(bin)
	cmd.Stdin = bytes.NewReader(in)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := proc.Run(ctx, cmd); ctx.Err() != nil {
		return nil, context.Cause(ctx)
	} else if err != nil {
		return nil, &runError{err, stderr.String()}
	}
	var frames []Frame
	if err := json.Unmarshal(out.Bytes(), &frames); err != nil {
		return nil, fmt.Errorf("the preview printed something other than frames: %w\n%s", err, out.String())
	}
	return frames, nil
}

// runError is a preview that did not start, or did not exit with success.
type runError struct {
	err    error
	stderr string
}

func (e *runError) Error() string {
	return fmt.Sprintf("the preview did not run: %v\n%s", e.err, e.stderr)
}

func (e *runError) Unwrap() error { return e.err }

// cannotRun reports a preview that did not start or that a signal killed, as a
// missing library does. One that exits with a status has given its answer.
func cannotRun(err error) bool {
	var failed *runError
	if !errors.As(err, &failed) {
		return false
	}
	var exit *exec.ExitError
	return !errors.As(failed.err, &exit) || exit.ExitCode() == -1
}

// hit reports whether the cache holds entry, whose age counts from here. One
// that cannot be touched is still a hit.
func hit(entry string) bool {
	if _, err := os.Stat(entry); err != nil {
		return false
	}
	now := time.Now()
	_ = os.Chtimes(entry, now, now)
	return true
}

// encodeStates writes states as the preview decodes them, where neither the list
// nor a state's watches may be null: nil is none of them, as it is in Go.
func encodeStates(states []State) ([]byte, error) {
	in := make([]State, len(states))
	copy(in, states)
	for i := range in {
		if in[i].Watches == nil {
			in[i].Watches = map[string]Sample{}
		}
	}
	return json.Marshal(in)
}

// compile writes the preview's Swift into dir and builds it there.
func compile(ctx context.Context, files []backend.File, dir string) (string, error) {
	swiftc, err := exec.LookPath("swiftc")
	if err != nil {
		return "", fmt.Errorf("swiftc is not on PATH: a preview is the Swift perch emits, compiled")
	}
	bin := filepath.Join(dir, "preview")
	args := []string{"-o", bin}
	for _, f := range files {
		p := filepath.Join(dir, f.Name)
		if err := os.WriteFile(p, f.Body, 0o644); err != nil {
			return "", err
		}
		args = append(args, p)
	}
	if out, err := proc.CombinedOutput(ctx, proc.Grouped(swiftc, args...)); ctx.Err() != nil {
		return "", context.Cause(ctx)
	} else if err != nil {
		return "", fmt.Errorf("compiling the preview: %w\n%s", err, out)
	}
	return bin, nil
}

// publish copies bin to the cache entry. The copy is staged beside the entry,
// since bin may be on another volume, and renamed whole, so no other build runs
// half of one.
func publish(bin, entry string) error {
	dir, name := filepath.Split(entry)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	src, err := os.Open(bin)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	staged, err := os.CreateTemp(dir, name+stagingInfix+"*")
	if err != nil {
		return err
	}
	_, err = io.Copy(staged, src)
	err = errors.Join(err, staged.Chmod(info.Mode().Perm()), staged.Close())
	if err == nil {
		err = os.Rename(staged.Name(), entry)
	}
	if err != nil {
		_ = os.Remove(staged.Name())
	}
	return err
}

// prune deletes the compiled previews nothing has used for keepUnused, and no
// file the cache did not name. One it cannot delete stays: a full cache is no
// reason to fail a build.
func (r Renderer) prune() {
	entries, err := os.ReadDir(r.CacheDir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-keepUnused)
	for _, e := range entries {
		if !cacheName.MatchString(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err == nil && info.Mode().IsRegular() && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(r.CacheDir, e.Name()))
		}
	}
}

// stagingInfix sets the name of an entry still being copied into the cache
// apart from the entry's own.
const stagingInfix = ".staging-"

// cacheName matches what the cache names its files: a sourceHash, or the staging
// copy of one, which a build that was killed leaves behind.
var cacheName = regexp.MustCompile(`^[0-9a-f]{32}(` + regexp.QuoteMeta(stagingInfix) + `[0-9]+)?$`)

// sourceHash names the cache entry for a preview's Swift.
func sourceHash(files []backend.File) string {
	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%s\x00%d\x00", f.Name, len(f.Body))
		h.Write(f.Body)
	}
	return hex.EncodeToString(h.Sum(nil))[:32]
}

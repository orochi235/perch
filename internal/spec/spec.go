// Package spec parses and validates menubar.yaml into the Spec that backends emit from.
package spec

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/orochi235/perch/v2/internal/spec/look"
	"github.com/orochi235/perch/v2/internal/spec/menu"
	"github.com/orochi235/perch/v2/internal/spec/node"
	"github.com/orochi235/perch/v2/internal/spec/template"
	"github.com/orochi235/perch/v2/internal/spec/watch"
)

// Spec is the validated contents of a menubar.yaml. It is perch's intermediate
// representation: backends emit from this and nothing else.
type Spec struct {
	App     App
	Watches []watch.Watch
	States  []template.State
	Status  []look.StatusRule
	Menu    []menu.Item
	// Unfilled is the submenus of Menu left out because no use filled their
	// outlets. A backend draws none of them, but checks them, ahead of Menu, which
	// has the ones with a header: condition again as that header alone.
	Unfilled []menu.Item
	Window   *Window
	Uses     []template.Use
}

// App is the identity and cadence of the generated status-bar app.
type App struct {
	Name     string
	ID       string
	Icon     look.Icon
	Tint     look.Tint
	Interval time.Duration
	// Sign is a keychain code signing identity. Empty signs the bundle ad-hoc,
	// which seals it but gives it a new identity on every build.
	Sign string
	// Quit is what quitting asks first. Empty quits without asking.
	Quit []menu.QuitRule
	// Hotkey opens the menu from any app.
	Hotkey menu.Hotkey
	// NoGutter drops the top-level menu's checkmark column, so its rows sit left.
	NoGutter bool
}

type rawSpec struct {
	App    yaml.Node `yaml:"app"`
	Watch  yaml.Node `yaml:"watch"`
	State  yaml.Node `yaml:"state"`
	Status yaml.Node `yaml:"status"`
	Menu   yaml.Node `yaml:"menu"`
	Window yaml.Node `yaml:"window"`
	Use    yaml.Node `yaml:"use"`
}

type rawApp struct {
	Name     yaml.Node `yaml:"name"`
	ID       yaml.Node `yaml:"id"`
	Icon     yaml.Node `yaml:"icon"`
	Tint     yaml.Node `yaml:"tint"`
	Interval string    `yaml:"interval"`
	Sign     yaml.Node `yaml:"sign"`
	Quit     yaml.Node `yaml:"quit"`
	Hotkey   yaml.Node `yaml:"hotkey"`
	Gutter   yaml.Node `yaml:"gutter"`
}

// Parse reads a menubar.yaml document into a Spec, with perch's shipped
// templates and no repo's.
func Parse(src []byte) (*Spec, error) { return ParseWith(src, template.In("", "")) }

// ParseIdentity reads only app.name and app.id, which say where an install
// went. Removing an app must not depend on artwork, templates or anything else
// a build needs, so it looks up those keys rather than decode the mappings
// around them, which refuses a key repeated anywhere in one.
func ParseIdentity(src []byte) (*Spec, error) {
	root, err := node.SoleDocument(src)
	if err != nil {
		return nil, err
	}
	app, err := node.Lookup(root, "app")
	if err != nil {
		return nil, err
	}
	nameNode, err := node.Lookup(app, "name")
	if err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	idNode, err := node.Lookup(app, "id")
	if err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	name, id, err := parseIdentity(nameNode, idNode)
	if err != nil {
		return nil, err
	}
	s := &Spec{App: App{Name: name, ID: id}}
	if err := s.validateIdentity(); err != nil {
		return nil, err
	}
	return s, nil
}

func parseIdentity(name, id *yaml.Node) (appName, appID string, err error) {
	if appName, err = node.String(name, "app.name"); err != nil {
		return "", "", err
	}
	appID, err = node.String(id, "app.id")
	return appName, appID, err
}

// ParseWith reads a menubar.yaml document into a Spec, finding the templates its
// use: block names in ts.
func ParseWith(src []byte, ts template.Source) (*Spec, error) {
	root, err := node.Document(src)
	if err != nil {
		return nil, err
	}
	if root == nil {
		return nil, fmt.Errorf("empty document")
	}
	var raw rawSpec
	// No path: project.Load has already named the file.
	if err := node.Strict(root, &raw, ""); err != nil {
		return nil, err
	}
	var app rawApp
	if raw.App.Kind != 0 && !node.IsNull(&raw.App) {
		if err := node.Strict(&raw.App, &app, "app"); err != nil {
			return nil, err
		}
	}
	uses, err := template.ParseUses(&raw.Use, ts)
	if err != nil {
		return nil, err
	}
	appIcon, err := look.ParseIcon(&app.Icon, "app.icon", look.HolesRefused)
	if err != nil {
		return nil, err
	}
	appTint, err := look.ParseTint(&app.Tint, "app.tint")
	if err != nil {
		return nil, err
	}
	name, id, err := parseIdentity(&app.Name, &app.ID)
	if err != nil {
		return nil, err
	}
	sign, err := node.StringOr(&app.Sign, "app.sign", "")
	if err != nil {
		return nil, err
	}
	s := &Spec{App: App{
		Name: name,
		ID:   id,
		Icon: appIcon,
		Tint: appTint,
		Sign: sign,
	}}
	if app.Interval != "" {
		d, err := time.ParseDuration(app.Interval)
		if err != nil {
			return nil, fmt.Errorf("app.interval: %w", err)
		}
		s.App.Interval = d
	}
	quit, err := menu.ParseQuit(&app.Quit)
	if err != nil {
		return nil, err
	}
	s.App.Quit = quit
	gutter, err := node.BoolOr(&app.Gutter, "app.gutter", true)
	if err != nil {
		return nil, err
	}
	s.App.NoGutter = !gutter
	if s.App.Hotkey, err = menu.ParseHotkey(&app.Hotkey, "app.hotkey"); err != nil {
		return nil, err
	}
	win, err := parseWindow(&raw.Window, s.App.Name)
	if err != nil {
		return nil, err
	}
	s.Window = win
	ws, err := watch.Parse(&raw.Watch)
	if err != nil {
		return nil, err
	}
	s.Watches = ws
	states, err := template.ParseStates(&raw.State)
	if err != nil {
		return nil, err
	}
	s.States = states
	st, err := look.ParseStatus(&raw.Status, "status")
	if err != nil {
		return nil, err
	}
	if s.Status, err = template.PlaceStatus(st, uses); err != nil {
		return nil, err
	}
	items, err := menu.Parse(&raw.Menu, "menu")
	if err != nil {
		return nil, err
	}
	if s.Menu, s.Unfilled, err = template.PlaceMenu(items, uses); err != nil {
		return nil, err
	}
	s.Uses = uses
	menu.GuardVerbs(s.Menu)
	s.Menu = menu.AddQuit(s.Menu)
	if err := s.validate(); err != nil {
		return nil, err
	}
	return s, nil
}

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
	Window  *Window
	Uses    []template.Use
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
	App    rawApp    `yaml:"app"`
	Watch  yaml.Node `yaml:"watch"`
	State  yaml.Node `yaml:"state"`
	Status yaml.Node `yaml:"status"`
	Menu   yaml.Node `yaml:"menu"`
	Window yaml.Node `yaml:"window"`
	Use    yaml.Node `yaml:"use"`
}

type rawApp struct {
	Name     string    `yaml:"name"`
	ID       string    `yaml:"id"`
	Icon     yaml.Node `yaml:"icon"`
	Tint     yaml.Node `yaml:"tint"`
	Interval string    `yaml:"interval"`
	Sign     string    `yaml:"sign"`
	Quit     yaml.Node `yaml:"quit"`
	Hotkey   string    `yaml:"hotkey"`
	Gutter   *bool     `yaml:"gutter"`
}

// Parse reads a menubar.yaml document into a Spec, with perch's shipped
// templates and no repo's.
func Parse(src []byte) (*Spec, error) { return ParseWith(src, template.In("")) }

// ParseIdentity reads only app.name and app.id, which say where an install
// went. Removing an app must not depend on artwork, templates or anything else
// a build needs.
func ParseIdentity(src []byte) (*Spec, error) {
	var raw struct {
		App struct {
			Name string `yaml:"name"`
			ID   string `yaml:"id"`
		} `yaml:"app"`
	}
	if err := yaml.Unmarshal(src, &raw); err != nil {
		return nil, err
	}
	s := &Spec{App: App{Name: raw.App.Name, ID: raw.App.ID}}
	if err := s.validateIdentity(); err != nil {
		return nil, err
	}
	return s, nil
}

// ParseWith reads a menubar.yaml document into a Spec, finding the templates its
// use: block names in ts.
func ParseWith(src []byte, ts template.Source) (*Spec, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return nil, fmt.Errorf("empty document")
	}
	root, err := node.ResolveAliases(doc.Content[0])
	if err != nil {
		return nil, err
	}
	var raw rawSpec
	// No path: project.Load has already named the file.
	if err := node.Strict(root, &raw, ""); err != nil {
		return nil, err
	}
	uses, err := template.ParseUses(&raw.Use, ts)
	if err != nil {
		return nil, err
	}
	appIcon, err := look.ParseIcon(&raw.App.Icon, "app.icon", look.HolesRefused)
	if err != nil {
		return nil, err
	}
	appTint, err := look.ParseTint(&raw.App.Tint, "app.tint")
	if err != nil {
		return nil, err
	}
	s := &Spec{App: App{
		Name: raw.App.Name,
		ID:   raw.App.ID,
		Icon: appIcon,
		Tint: appTint,
		Sign: raw.App.Sign,
	}}
	if raw.App.Interval != "" {
		d, err := time.ParseDuration(raw.App.Interval)
		if err != nil {
			return nil, fmt.Errorf("app.interval: %w", err)
		}
		s.App.Interval = d
	}
	quit, err := menu.ParseQuit(&raw.App.Quit)
	if err != nil {
		return nil, err
	}
	s.App.Quit = quit
	s.App.NoGutter = raw.App.Gutter != nil && !*raw.App.Gutter
	if s.App.Hotkey, err = menu.ParseHotkey(raw.App.Hotkey, "app.hotkey"); err != nil {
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
	if s.Menu, err = template.PlaceMenu(items, uses); err != nil {
		return nil, err
	}
	s.Uses = uses
	menu.ApplyVerbDefaults(s.Menu)
	s.Menu = menu.AddQuit(s.Menu)
	if err := s.validate(); err != nil {
		return nil, err
	}
	return s, nil
}

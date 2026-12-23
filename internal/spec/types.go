package spec

import (
	"github.com/orochi235/perch/v2/internal/spec/look"
	"github.com/orochi235/perch/v2/internal/spec/menu"
	"github.com/orochi235/perch/v2/internal/spec/template"
	"github.com/orochi235/perch/v2/internal/spec/watch"
)

// A Spec is built from its subpackages' types. Everything that reads one gets
// them here, so only the parser deals with how it is divided.

type (
	Icon       = look.Icon
	Tint       = look.Tint
	Badges     = look.Badges
	StatusRule = look.StatusRule

	Item   = menu.Item
	Action = menu.Action
	Hotkey = menu.Hotkey

	Watch    = watch.Watch
	Type     = watch.Type
	TypeKind = watch.TypeKind
	Field    = watch.Field

	Use            = template.Use
	State          = template.State
	TemplateSource = template.Source
)

const (
	ActionNone   = menu.ActionNone
	ActionRun    = menu.ActionRun
	ActionOpen   = menu.ActionOpen
	ActionPost   = menu.ActionPost
	ActionQuit   = menu.ActionQuit
	ActionAgent  = menu.ActionAgent
	ActionSwift  = menu.ActionSwift
	ActionWindow = menu.ActionWindow

	WatchRun         = watch.WatchRun
	WatchHTTP        = watch.WatchHTTP
	WatchExists      = watch.WatchExists
	WatchLaunchAgent = watch.WatchLaunchAgent

	TypeAny    = watch.TypeAny
	TypeBool   = watch.TypeBool
	TypeInt    = watch.TypeInt
	TypeDouble = watch.TypeDouble
	TypeString = watch.TypeString
	TypeList   = watch.TypeList
	TypeObject = watch.TypeObject
)

// SystemColors is look.SystemColors.
var SystemColors = look.SystemColors

// HotkeyKeys is menu.HotkeyKeys.
func HotkeyKeys() []string { return menu.HotkeyKeys() }

// TemplatesIn is template.In.
func TemplatesIn(root, dir string) TemplateSource { return template.In(root, dir) }

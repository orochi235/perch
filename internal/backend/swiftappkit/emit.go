// Package swiftappkit emits a macOS status-bar app in Swift from a Spec.
package swiftappkit

import (
	_ "embed"

	"github.com/orochi235/perch/v2/internal/backend"
	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/render"
	"github.com/orochi235/perch/v2/internal/backend/swiftappkit/swift"
	"github.com/orochi235/perch/v2/internal/spec"
)

//go:embed runtime/Runtime.swift
var runtimeSwift []byte

//go:embed runtime/Actions.swift
var actionsSwift []byte

//go:embed runtime/icon/Icon.swift
var iconSwift []byte

//go:embed runtime/menu/Field.swift
var fieldSwift []byte

//go:embed runtime/menu/Menu.swift
var menuSwift []byte

//go:embed runtime/menu/Badge.swift
var badgeSwift []byte

//go:embed runtime/menu/Look.swift
var lookSwift []byte

// runtimeFiles is the Swift every app is built on, whatever its spec says. The
// files below come only with a feature, so their types start with Perch: adding
// the feature must not clash with a type menubar/Sources/ already has.
func runtimeFiles() []backend.File {
	return []backend.File{
		{Name: "Runtime.swift", Body: runtimeSwift},
		{Name: "Actions.swift", Body: actionsSwift},
		{Name: "Icon.swift", Body: iconSwift},
		{Name: "Field.swift", Body: fieldSwift},
		{Name: "Menu.swift", Body: menuSwift},
		{Name: "Badge.swift", Body: badgeSwift},
		{Name: "Look.swift", Body: lookSwift},
	}
}

//go:embed runtime/window/Window.swift
var windowSwift []byte

//go:embed runtime/window/Hotkey.swift
var hotkeySwift []byte

//go:embed runtime/window/WindowHotkey.swift
var windowHotkeySwift []byte

// Backend is the only backend perch ships.
type Backend struct{}

func New() *Backend { return &Backend{} }

func (*Backend) Name() string { return "swift-appkit" }

// Emit renders the whole generated directory. Nothing outside it is written.
func (*Backend) Emit(s *spec.Spec) ([]backend.File, error) {
	fixed := runtimeFiles()
	// Only when there is a window, so an app without one links no WebKit.
	if s.Window != nil {
		fixed = append(fixed, backend.File{Name: "Window.swift", Body: windowSwift})
	}
	// Likewise Carbon.
	if s.App.Hotkey.IsSet() {
		fixed = append(fixed, backend.File{Name: "Hotkey.swift", Body: hotkeySwift})
	}
	if s.Window != nil && s.App.Hotkey.IsSet() {
		fixed = append(fixed, backend.File{Name: "WindowHotkey.swift", Body: windowHotkeySwift})
	}
	return emitFiles(s, fixed, render.Emit, emitMain)
}

// emitFiles renders the fixed files, the shapes, and PerchRender.swift and the main
// on top of it, each the app's or the preview's.
func emitFiles(s *spec.Spec, fixed []backend.File, renderer func(*spec.Spec, swift.Names) (string, error), main func(*spec.Spec, swift.Names) string) ([]backend.File, error) {
	files := fixed
	n := swift.NameStructs(s)
	if shapes := swift.EmitShapes(s, n); shapes != "" {
		files = append(files, backend.File{Name: "Shapes.swift", Body: []byte(shapes)})
	}
	rendered, err := renderer(s, n)
	if err != nil {
		return nil, err
	}
	files = append(files, backend.File{Name: "Render.swift", Body: []byte(rendered)})
	for i := range files {
		files[i].Name = emittedName(files[i].Name)
	}
	return append(files, backend.File{Name: "main.swift", Body: []byte(main(s, n))}), nil
}

// emittedName is what a file is called in Generated/. swiftc refuses two files
// of one name, and menubar/Sources/ is compiled with these, so perch keeps to
// names an author would not pick. Only main.swift goes without: swiftc runs the
// top-level code of the file with that name.
func emittedName(name string) string { return "Perch" + name }

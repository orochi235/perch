package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/orochi235/perch/v2/internal/install"
	"github.com/orochi235/perch/v2/internal/project"
)

// bundleApp compiles the project's Swift into an .app at dest. A signal caught
// while it compiles stops it before dest is replaced.
func bundleApp(p *project.Project, dest string, e *env, s *stops) (install.App, error) {
	app := install.App{Name: p.Spec.App.Name, ID: p.Spec.App.ID, Executable: p.Spec.App.Name, Identity: p.Spec.App.Sign}
	sources, err := p.SwiftSources()
	if err != nil {
		return app, err
	}
	icon, err := findAppIcon(p)
	if err != nil {
		return app, err
	}
	if icon != "" {
		app.IconFile = "AppIcon"
	}
	compile := e.compile
	if compile == nil {
		compile = install.SwiftC
	}
	fmt.Fprintln(e.out, "compiling…")
	return app, install.BuildBundle(install.BundleOpts{
		App:     app,
		Sources: sources,
		Dest:    dest,
		Compile: func(sources []string, out string) error {
			err := compile(sources, out)
			if stop := s.caught(); stop != nil {
				return stop
			}
			return err
		},
		Icons:   p.IconsDir(),
		AppIcon: icon,
	})
}

// findAppIcon is the path of the Dock tile artwork, or "" when the project has
// none. Artwork that is there and cannot be reached, a broken link included, is
// an error: the app would otherwise build with a generic tile.
func findAppIcon(p *project.Project) (string, error) {
	path := p.AppIconPath()
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("app icon: %w", err)
	}
	return path, nil
}

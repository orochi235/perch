package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/orochi235/perch/v2/internal/install"
	"github.com/orochi235/perch/v2/internal/project"
)

// appOf is the app a project builds, before its artwork is looked for.
func appOf(p *project.Project) install.App {
	return install.App{Name: p.Spec.App.Name, ID: p.Spec.App.ID, Executable: p.Spec.App.Name, Identity: p.Spec.App.Sign}
}

// executable is where an app's binary is in its bundle.
func executable(bundle string, app install.App) string {
	return filepath.Join(bundle, "Contents", "MacOS", app.Executable)
}

// bundleApp compiles the project's Swift into an .app at dest. A signal caught
// while it compiles stops it before dest is replaced. A replaced app that could
// not be deleted is only reported, since the new one is in place.
func bundleApp(p *project.Project, app install.App, dest string, e *env, s *stops) error {
	sources, err := p.SwiftSources()
	if err != nil {
		return err
	}
	icon, err := findAppIcon(p)
	if err != nil {
		return err
	}
	if icon != "" {
		app.IconFile = "AppIcon"
	}
	compile := e.compile
	if compile == nil {
		compile = install.SwiftC
	}
	fmt.Fprintln(e.out, "compiling…")
	err = install.BuildBundle(install.BundleOpts{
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
	var left *install.Leftover
	if errors.As(err, &left) {
		fmt.Fprintf(e.out, "  %v\n", left)
		return nil
	}
	return err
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

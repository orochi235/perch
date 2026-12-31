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

// stageApp compiles the project's Swift into an .app to be published at dest. A
// signal caught before that ends the build, and is the error. commit is
// install.BundleOpts.Commit.
func stageApp(p *project.Project, app install.App, dest string, commit func() error, e *env, s *stops) (*install.Staged, error) {
	sources, err := p.SwiftSources()
	if err != nil {
		return nil, err
	}
	icon, err := findAppIcon(p)
	if err != nil {
		return nil, err
	}
	if icon != "" {
		app.IconFile = "AppIcon"
	}
	fmt.Fprintln(e.out, "compiling…")
	return install.StageBundle(install.BundleOpts{
		Ctx:     s.ctx,
		App:     app,
		Sources: sources,
		Dest:    dest,
		Compile: e.compile,
		Sign:    e.sign,
		Icons:   p.Icons,
		AppIcon: icon,
		Commit:  commit,
	})
}

// publishApp puts a staged app in place. A replaced app that could not be
// deleted is only reported, since the new one is in place.
func publishApp(built *install.Staged, e *env) error {
	err := built.Publish()
	var left *install.Leftover
	if errors.As(err, &left) {
		fmt.Fprintf(e.out, "  %v\n", left)
		return nil
	}
	return err
}

// findAppIcon is the path of the Dock tile artwork, or "" when the project has
// none. Artwork that is there and cannot be used, a broken link or a pipe say, is
// an error: the app would otherwise build with a generic tile, or never.
func findAppIcon(p *project.Project) (string, error) {
	path := p.AppIconPath()
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err := project.CheckArtwork(path); err != nil {
		return "", fmt.Errorf("app icon: %w", err)
	}
	return path, nil
}

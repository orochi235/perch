package install

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/orochi235/perch/v2/internal/files"
)

func stubCompiler(body string) Compiler {
	return func(_ context.Context, sources []string, out string) error {
		return os.WriteFile(out, []byte(body), 0o755)
	}
}

func failingCompiler(_ context.Context, sources []string, out string) error {
	return errors.New("swiftc: error: no such module")
}

func opts(dest string, c Compiler) BundleOpts {
	return BundleOpts{
		App:     App{Name: "onto", ID: "dev.onto.menubar", Executable: "onto"},
		Sources: []string{"main.swift"},
		Dest:    dest,
		Compile: c,
		Sign:    func(context.Context, string, string) error { return nil },
	}
}

func TestBuildBundleLaysOutTheApp(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "onto.app")
	if err := BuildBundle(opts(dest, stubCompiler("BINARY"))); err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	bin := filepath.Join(dest, "Contents", "MacOS", "onto")
	if b, err := os.ReadFile(bin); err != nil || string(b) != "BINARY" {
		t.Errorf("executable not at %s: %v", bin, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "Contents", "Info.plist")); err != nil {
		t.Errorf("no Info.plist: %v", err)
	}
}

// A failed compile must not damage a working install — the fix the other app has
// and brainhouse never got.
func TestBuildBundleLeavesAWorkingInstallAloneWhenCompilationFails(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "onto.app")
	if err := BuildBundle(opts(dest, stubCompiler("GOOD"))); err != nil {
		t.Fatalf("first build: %v", err)
	}
	if err := BuildBundle(opts(dest, failingCompiler)); err == nil {
		t.Fatal("want the compile error to surface, got nil")
	}
	bin := filepath.Join(dest, "Contents", "MacOS", "onto")
	if b, err := os.ReadFile(bin); err != nil || string(b) != "GOOD" {
		t.Errorf("the working install was damaged: %q %v", b, err)
	}
}

// Publishing can fail after the build has succeeded, as when another install to
// the same place lands first. Here the staged bundle is gone by then.
func TestBuildBundlePutsTheOldAppBackWhenTheNewOneCannotBePublished(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "onto.app")
	if err := BuildBundle(opts(dest, stubCompiler("GOOD"))); err != nil {
		t.Fatalf("first build: %v", err)
	}
	o := opts(dest, stubCompiler("NEW"))
	o.Sign = func(_ context.Context, bundle, _ string) error { return os.RemoveAll(bundle) }
	if err := BuildBundle(o); err == nil {
		t.Fatal("want the failed rename to surface, got nil")
	}
	if b, err := os.ReadFile(filepath.Join(dest, "Contents", "MacOS", "onto")); err != nil || string(b) != "GOOD" {
		t.Errorf("the working install was lost: %q %v", b, err)
	}
	wantOnly(t, dest)
}

// Two projects can share an app.name, and the other's install can land while
// this one compiles, after the check that dest is free.
func TestBuildBundleLeavesAnAppInstalledDuringTheCompileAlone(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "onto.app")
	o := opts(dest, stubCompiler("MINE"))
	o.Sign = func(context.Context, string, string) error {
		other := opts(dest, stubCompiler("THEIRS"))
		other.App.ID = "dev.other.menubar"
		return BuildBundle(other)
	}
	err := BuildBundle(o)
	if err == nil || !strings.Contains(err.Error(), dest+" belongs to dev.other.menubar") {
		t.Errorf("BuildBundle: %v, want it to name the app already there", err)
	}
	if b, err := os.ReadFile(filepath.Join(dest, "Contents", "MacOS", "onto")); err != nil || string(b) != "THEIRS" {
		t.Errorf("the other app was lost: %q %v", b, err)
	}
	wantOnly(t, dest)
}

// Without a lock to keep it out, another app's install can land at the very last
// moment. While this app is installed it must find it there; on a first install
// it gets there first, and is put back.
func TestBuildBundleLeavesAnAppInstalledAsItIsPublishedAlone(t *testing.T) {
	for name, tc := range map[string]struct {
		first bool
		want  string
	}{
		"a reinstall":          {false, "MINE"},
		"over the other's app": {true, "THEIRS"},
	} {
		t.Run(name, func(t *testing.T) {
			dest := filepath.Join(t.TempDir(), "onto.app")
			var refused error
			swap := files.Exchange
			t.Cleanup(func() { exchange = files.Exchange })
			other := opts(dest, stubCompiler("THEIRS"))
			other.App.ID = "dev.other.menubar"
			if !tc.first {
				if err := BuildBundle(opts(dest, stubCompiler("OLD"))); err != nil {
					t.Fatal(err)
				}
			}
			exchange = func(a, b string) error {
				exchange = swap
				refused = BuildBundle(other)
				return swap(a, b)
			}
			err := BuildBundle(opts(dest, stubCompiler("MINE")))
			if tc.first {
				err, refused = refused, err
			}
			if err != nil || refused == nil || !strings.Contains(refused.Error(), dest+" belongs to ") {
				t.Errorf("the winner got %v and the loser %v, want nil and a refusal", err, refused)
			}
			if b, err := os.ReadFile(filepath.Join(dest, "Contents", "MacOS", "onto")); err != nil || string(b) != tc.want {
				t.Errorf("installed = %q, %v, want %q", b, err, tc.want)
			}
			wantOnly(t, dest)
		})
	}
}

// wantOnly fails if anything but the bundle is left in its directory.
func wantOnly(t *testing.T, dest string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(dest))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != filepath.Base(dest) {
			t.Errorf("%s was left beside the app", e.Name())
		}
	}
}

// A resource dropped from the spec must not linger in the installed bundle.
func TestBuildBundleReplacesRatherThanMergesTheBundle(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "onto.app")
	if err := BuildBundle(opts(dest, stubCompiler("GOOD"))); err != nil {
		t.Fatalf("first build: %v", err)
	}
	stale := filepath.Join(dest, "Contents", "Resources", "gone.txt")
	if err := os.MkdirAll(filepath.Dir(stale), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := BuildBundle(opts(dest, stubCompiler("GOOD2"))); err != nil {
		t.Fatalf("rebuild: %v", err)
	}
	if _, err := os.Stat(stale); err == nil {
		t.Error("a file dropped from the build survived the rebuild")
	}
	wantOnly(t, dest)
}

// A signature seals what is in the bundle, so it has to be the last thing the
// staged build does — and it has to happen before the rename, or a bundle would
// briefly be installed unsigned.
func TestBuildBundleSignsTheStagedBundleLast(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "onto.app")
	var signed, identity string
	var sawInfo, sawIcon bool
	o := opts(dest, stubCompiler("BINARY"))
	o.App.Identity = "perch local signing"
	o.Icons = iconsDir(t)
	o.Sign = func(_ context.Context, bundle, id string) error {
		signed, identity = bundle, id
		_, err := os.Stat(filepath.Join(bundle, "Contents", "Info.plist"))
		sawInfo = err == nil
		_, err = os.Stat(filepath.Join(bundle, "Contents", "Resources", "o-0.png"))
		sawIcon = err == nil
		return nil
	}
	if err := BuildBundle(o); err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	if identity != "perch local signing" {
		t.Errorf("identity = %q, want app.sign", identity)
	}
	if signed == dest {
		t.Error("signed the installed bundle; it must sign the staged one, before the rename")
	}
	if !sawInfo || !sawIcon {
		t.Errorf("signed before the bundle was complete: Info.plist=%v icon=%v", sawInfo, sawIcon)
	}
}

// An identity the keychain does not hold fails the install rather than falling
// back to ad-hoc: the fallback works, which is what would make losing a stable
// identity — and with it every permission granted to the app — go unnoticed.
func TestBuildBundleFailsWhenSigningFails(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "onto.app")
	o := opts(dest, stubCompiler("BINARY"))
	o.Sign = func(context.Context, string, string) error { return errors.New("no identity found matching") }
	if err := BuildBundle(o); err == nil {
		t.Fatal("a failed signature was accepted")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Error("an unsigned bundle was installed")
	}
}

// Artwork the bundle goes without is an app that draws nothing in its place, so
// a directory that cannot be listed stops the build.
func TestBuildBundleReportsAnIconsDirectoryItCannotRead(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads any directory")
	}
	o := opts(filepath.Join(t.TempDir(), "onto.app"), stubCompiler("BINARY"))
	o.Icons = iconsDir(t)
	if err := os.Chmod(o.Icons, 0o311); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(o.Icons, 0o755) })
	if err := BuildBundle(o); err == nil {
		t.Error("a bundle was built without the artwork it could not list")
	}
}

// An asset archive unpacked beside the icons is no artwork, whatever its name.
func TestBuildBundleCopiesIconsAndSkipsDirectories(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "onto.app")
	o := opts(dest, stubCompiler("BINARY"))
	o.Icons = iconsDir(t)
	if err := os.Mkdir(filepath.Join(o.Icons, "archive.png"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("o-0.png", filepath.Join(o.Icons, "linked.png")); err != nil {
		t.Fatal(err)
	}
	if err := BuildBundle(o); err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	resources := filepath.Join(dest, "Contents", "Resources")
	for _, name := range []string{"o-0.png", "linked.png"} {
		if b, err := os.ReadFile(filepath.Join(resources, name)); err != nil || string(b) != "PNG" {
			t.Errorf("%s was not copied: %q %v", name, b, err)
		}
	}
	if _, err := os.Stat(filepath.Join(resources, "archive.png")); err == nil {
		t.Error("the directory archive.png was copied")
	}
}

// Logo.png and logo.png are two files on one volume and may be one on the
// app's. Writing the second over the first would show the wrong artwork.
func TestAnIconIsNotWrittenOverAnother(t *testing.T) {
	path := filepath.Join(iconsDir(t), "o-0.png")
	if err := writeIcon(path, []byte("OTHER")); err == nil || !strings.Contains(err.Error(), "o-0.png") {
		t.Errorf("writeIcon = %v, want it to name the file", err)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "PNG" {
		t.Errorf("the first icon is now %q, %v", b, err)
	}
}

func iconsDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "o-0.png"), []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestBundleWritesAnAppIconWhenOneIsThere(t *testing.T) {
	requireIconTools(t)
	dir := t.TempDir()
	icon := filepath.Join(dir, "AppIcon.png")
	writeTestPNG(t, icon, 512)

	dest := filepath.Join(dir, "W.app")
	err := BuildBundle(BundleOpts{
		App:     App{Name: "W", ID: "dev.example.w", Executable: "W", IconFile: "AppIcon"},
		Dest:    dest,
		AppIcon: icon,
		Compile: func(_ context.Context, sources []string, out string) error {
			return os.WriteFile(out, []byte("x"), 0o755)
		},
		Sign: func(_ context.Context, bundle, identity string) error { return nil },
	})
	if err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "Contents", "Resources", "AppIcon.icns")); err != nil {
		t.Errorf("no AppIcon.icns in the bundle: %v", err)
	}
	info, err := os.ReadFile(filepath.Join(dest, "Contents", "Info.plist"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(info), "<key>CFBundleIconFile</key>") {
		t.Error("Info.plist names no icon, so the Dock tile stays generic")
	}
}

func TestBundleWithoutAnAppIconNamesNone(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "W.app")
	err := BuildBundle(BundleOpts{
		App:  App{Name: "W", ID: "dev.example.w", Executable: "W"},
		Dest: dest,
		Compile: func(_ context.Context, sources []string, out string) error {
			return os.WriteFile(out, []byte("x"), 0o755)
		},
		Sign: func(_ context.Context, bundle, identity string) error { return nil },
	})
	if err != nil {
		t.Fatalf("BuildBundle: %v", err)
	}
	info, err := os.ReadFile(filepath.Join(dest, "Contents", "Info.plist"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(info), "CFBundleIconFile") {
		t.Error("named an icon that is not there")
	}
}

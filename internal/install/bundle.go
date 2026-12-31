package install

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/orochi235/perch/v2/internal/files"
)

// Compiler turns Swift sources into one executable. It is a function so a test
// can stand in for swiftc. Canceling ctx ends the compile.
type Compiler func(ctx context.Context, sources []string, out string) error

// SwiftC compiles with the Swift toolchain on PATH.
func SwiftC(ctx context.Context, sources []string, out string) error {
	args := []string{"-O", "-o", out}
	for _, src := range sources {
		arg, err := pathArg(src)
		if err != nil {
			return err
		}
		args = append(args, arg)
	}
	cmd := grouped("swiftc", args...)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	if err := runTool(ctx, cmd); err != nil {
		return fmt.Errorf("swiftc: %w", err)
	}
	return nil
}

// pathArg is path as a command's argument: absolute, or a directory named -demo
// reads as an option, and @demo as a file of arguments. A leading ./ is not
// enough, since swiftc cleans it off before handing the path to its frontend.
func pathArg(path string) (string, error) { return filepath.Abs(path) }

// Signer signs a staged bundle. It is a function so a test can stand in for
// codesign. Canceling ctx ends the signing.
type Signer func(ctx context.Context, bundle, identity string) error

// Codesign signs the bundle with identity, or ad-hoc when it is empty. Signing
// the bundle rather than leaving the linker's signature on the executable is
// what seals Info.plist and Resources; naming an identity is what gives the
// bundle the same designated requirement after every rebuild, so a permission
// granted once — Local Network, say — still matches.
func Codesign(ctx context.Context, bundle, identity string) error {
	if identity == "" {
		identity = "-"
	}
	out, err := toolOutput(ctx, "codesign", "--force", "--sign", identity, bundle)
	if err != nil {
		return fmt.Errorf("codesign as %q: %w: %s", identity, err, out)
	}
	return nil
}

// BundleOpts describes one .app build.
type BundleOpts struct {
	// Ctx stops the build when it is canceled: Dest is left as it was, and
	// BuildBundle returns the cause. Nil is a build nothing stops.
	Ctx     context.Context
	App     App
	Sources []string
	Dest    string
	Compile Compiler
	Sign    Signer
	// Icons is a directory whose .png files are copied into Resources. Absent
	// or empty is ordinary: a spec using only SF Symbols needs no artwork.
	Icons string
	// AppIcon is a source .png rendered into Resources/<App.IconFile>.icns.
	// Empty is ordinary: only an app that takes a Dock tile needs one.
	AppIcon string
	// Ready is called once the app is built and signed, right before Dest is
	// replaced. Its error, or a stop during it, leaves Dest as it was. Nil is
	// nothing to do.
	Ready func() error
}

// Leftover is BuildBundle's error for an app that is installed and working, with
// what it replaced not fully deleted. Any other error means the build was not installed.
type Leftover struct {
	Path string // the directory holding what is left
	Err  error
}

func (l *Leftover) Error() string {
	return fmt.Sprintf("the replaced app is still at %s: %v", l.Path, l.Err)
}

func (l *Leftover) Unwrap() error { return l.Err }

// BuildBundle stages a complete .app in a temporary directory and only then
// replaces Dest, refusing one that is another app's. Two failures this avoids: a
// failed build damaging a working install, and a resource dropped from the
// build lingering in the old bundle.
func BuildBundle(o BundleOpts) error {
	if o.Ctx == nil {
		o.Ctx = context.Background()
	}
	if o.Compile == nil {
		o.Compile = SwiftC
	}
	if o.Sign == nil {
		o.Sign = Codesign
	}
	if err := CheckOwner(o.Dest, o.App.ID); err != nil {
		return refusal(err)
	}
	// Staged beside Dest rather than in the system temp dir: the final step is a
	// rename, and a rename across filesystems fails.
	if err := os.MkdirAll(filepath.Dir(o.Dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(o.Dest), ".perch-build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	staged := filepath.Join(tmp, filepath.Base(o.Dest))
	err = stage(o, staged)
	if err == nil && o.Ready != nil && o.Ctx.Err() == nil {
		err = o.Ready()
	}
	// The last look at Ctx: once publishing starts, it finishes. A stop also
	// outranks the error of whatever it cut short.
	if o.Ctx.Err() != nil {
		return context.Cause(o.Ctx)
	}
	if err != nil {
		return err
	}
	return publish(staged, o.Dest, o.App.ID)
}

// stage builds the whole of the .app at staged.
func stage(o BundleOpts, staged string) error {
	macos := filepath.Join(staged, "Contents", "MacOS")
	if err := os.MkdirAll(macos, 0o755); err != nil {
		return err
	}
	if err := o.Compile(o.Ctx, o.Sources, filepath.Join(macos, o.App.Executable)); err != nil {
		return err
	}
	if err := copyIcons(o.Icons, filepath.Join(staged, "Contents", "Resources")); err != nil {
		return err
	}
	if o.AppIcon != "" {
		icns := filepath.Join(staged, "Contents", "Resources", o.App.IconFile+".icns")
		if err := BuildICNS(o.Ctx, o.AppIcon, icns); err != nil {
			return err
		}
	}
	info := filepath.Join(staged, "Contents", "Info.plist")
	if err := os.WriteFile(info, []byte(InfoPlist(o.App)), 0o644); err != nil {
		return err
	}
	// Last, because a signature seals what is already in the bundle.
	return o.Sign(o.Ctx, staged, o.App.Identity)
}

// refusal is what an install over another app's bundle fails with.
func refusal(err error) error {
	return fmt.Errorf("%w; give this app another app.name, or remove that one first", err)
}

// publish moves staged to dest. A bundle already there is set aside beside it,
// deleted only once the new one is in place, and put back if that fails or if it
// is not id's: another app can have been installed there during the compile.
func publish(staged, dest, id string) error {
	dir, err := os.MkdirTemp(filepath.Dir(dest), ".perch-old-")
	if err != nil {
		return err
	}
	old := filepath.Join(dir, filepath.Base(dest))
	aside := os.Rename(dest, old)
	if aside != nil && !errors.Is(aside, fs.ErrNotExist) {
		_ = os.Remove(dir)
		return fmt.Errorf("replacing %s: %w", dest, aside)
	}
	if aside == nil {
		if err := checkOwnerAt(old, dest, id); err != nil {
			err = refusal(err)
			// Another app's bundle is never deleted, whatever is at dest by now.
			if back := os.Rename(old, dest); back != nil {
				return fmt.Errorf("%w; that app is now at %s: %w", err, old, back)
			}
			_ = os.Remove(dir)
			return err
		}
	}
	if err := os.Rename(staged, dest); err != nil {
		err = fmt.Errorf("installing %s: %w", dest, err)
		if aside == nil {
			if back := os.Rename(old, dest); back != nil {
				// With something at dest, another install got there first and
				// the old app is spent. Otherwise this is the only copy.
				if _, gone := os.Lstat(dest); gone != nil {
					return fmt.Errorf("%w; the previous app is at %s: %w", err, old, back)
				}
			}
		}
		_ = os.RemoveAll(dir)
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return &Leftover{Path: dir, Err: err}
	}
	return nil
}

// copyIcons stages every .png beside the spec. Nothing is filtered against what
// the spec references: an icon chosen by a status rule is still referenced, and
// working that out here would duplicate the check Load already makes.
func copyIcons(src, dest string) error {
	if src == "" {
		return nil
	}
	matches, err := files.WithExt(src, ".png")
	if err != nil || len(matches) == 0 {
		return err
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	for _, m := range matches {
		body, err := os.ReadFile(m)
		if err != nil {
			return err
		}
		if err := writeIcon(filepath.Join(dest, filepath.Base(m)), body); err != nil {
			return err
		}
	}
	return nil
}

// writeIcon writes one icon into a directory that holds only the others, so a
// file already at path is one whose name this volume takes for the same.
func writeIcon(path string, body []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("cannot bundle the icon %s: another icon's name differs from it only in case, and they are one file on the volume of the app; rename one", filepath.Base(path))
	}
	if err != nil {
		return err
	}
	_, err = f.Write(body)
	return errors.Join(err, f.Close())
}

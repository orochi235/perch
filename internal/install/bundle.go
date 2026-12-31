package install

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/proc"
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
	cmd := proc.Grouped("swiftc", args...)
	cmd.Stderr = os.Stderr
	cmd.Stdout = os.Stdout
	if err := proc.Run(ctx, cmd); err != nil {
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
	// Ctx stops the build when it is canceled: Dest is left as it was, and the
	// cause is the error. Nil is a build nothing stops.
	Ctx     context.Context
	App     App
	Sources []string
	Dest    string
	Compile Compiler
	Sign    Signer
	// Icons is artwork put in Resources as it is, already checked. None is
	// ordinary: a spec using only SF Symbols needs no artwork.
	Icons []files.File
	// AppIcon is a source .png rendered into Resources/<App.IconFile>.icns.
	// Empty is ordinary: only an app that takes a Dock tile needs one.
	AppIcon string
	// Commit does what has to agree with the app at Dest, once it is there. An
	// error from it puts back what was at Dest and fails the build. Nil is a
	// build with nothing more to do.
	Commit func() error
}

// Leftover is the error for an app that is out of its place but not fully
// deleted. From Publish, the new one is installed and working, and any other
// error means that it is not.
type Leftover struct {
	Path string // the directory holding what is left
	Err  error
}

func (l *Leftover) Error() string {
	return fmt.Sprintf("the old app is still at %s: %v", l.Path, l.Err)
}

func (l *Leftover) Unwrap() error { return l.Err }

// BuildBundle stages a complete .app in a temporary directory and only then
// exchanges it for Dest, refusing one that is not this app. Two failures this
// avoids: a failed build damaging a working install, and a resource dropped from
// the build lingering in the old bundle.
func BuildBundle(o BundleOpts) error {
	b, err := StageBundle(o)
	if err != nil {
		return err
	}
	return b.Publish()
}

// Staged is a complete .app that is not at its Dest yet.
type Staged struct {
	o    BundleOpts
	tmp  string
	held *os.File // tmp, locked for as long as this is at work in it
}

func (b *Staged) app() string { return filepath.Join(b.tmp, filepath.Base(b.o.Dest)) }

// Discard deletes what was staged. After Publish there is nothing left to delete.
func (b *Staged) Discard() {
	if b.tmp != "" {
		_ = discard(b.tmp)
	}
	_ = b.held.Close()
}

// StageBundle is the slow half of BuildBundle, which changes nothing at Dest. The
// caller has to Publish or Discard what it returns.
func StageBundle(o BundleOpts) (_ *Staged, err error) {
	if o.Ctx == nil {
		o.Ctx = context.Background()
	}
	if o.Compile == nil {
		o.Compile = SwiftC
	}
	if o.Sign == nil {
		o.Sign = Codesign
	}
	if _, err := CheckOwner(o.Dest, o.App.ID); err != nil {
		return nil, refusal(err)
	}
	// Staged beside Dest rather than in the system temp dir: the final step is a
	// rename, and a rename across filesystems fails.
	if err := os.MkdirAll(filepath.Dir(o.Dest), 0o755); err != nil {
		return nil, err
	}
	tmp, held, err := hold(func() (string, error) { return os.MkdirTemp(filepath.Dir(o.Dest), buildPrefix) })
	if err != nil {
		return nil, err
	}
	b := &Staged{o: o, tmp: tmp, held: held}
	err = stage(o, b.app())
	// A stop outranks the error of whatever it cut short.
	if o.Ctx.Err() != nil {
		err = context.Cause(o.Ctx)
	}
	if err != nil {
		b.Discard()
		return nil, err
	}
	return b, nil
}

// Publish puts the app at Dest, unless Ctx has been canceled by now: once
// publishing starts, it finishes.
func (b *Staged) Publish() error {
	defer b.Discard()
	if b.o.Ctx.Err() != nil {
		return context.Cause(b.o.Ctx)
	}
	only, err := publish(b.app(), b.o.Dest, b.o.App.ID, b.o.Commit)
	tmp := b.tmp
	if only != "" {
		b.tmp = "" // it holds the only copy of an app, so nothing deletes it
	}
	if err != nil {
		return err
	}
	b.tmp = ""
	return discard(tmp) // the replaced app is in it now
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
	if err := writeIcons(o.Icons, filepath.Join(staged, "Contents", "Resources")); err != nil {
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

// refusal is what an install over something not its own fails with.
func refusal(err error) error {
	if errors.Is(err, ErrUnidentified) || errors.Is(err, errNoBundle) {
		return fmt.Errorf("%w; move it out of the way first", err)
	}
	return fmt.Errorf("%w; give this app another app.name, or move that one away first", err)
}

// publish puts staged at dest in one step and then calls commit, if there is
// one. The app that was there is left beside staged, for the caller to delete,
// and is put back if commit fails or if it is not id's. An error leaves dest as
// it was, or names where the app that was there is and returns that as only: the
// only copy, which is not to be deleted.
func publish(staged, dest, id string, commit func() error) (only string, err error) {
	// Again, since another app can have been installed there during the compile.
	check := func(at string) error {
		if _, err := checkOwnerAt(at, dest, id); err != nil {
			return refusal(err)
		}
		return nil
	}
	if err := check(dest); err != nil {
		return "", err
	}
	keep := func(only string) string {
		return filepath.Join(keepAside(filepath.Dir(only)), filepath.Base(only))
	}
	old, only, err := replaceOurs(staged, dest, check, keep)
	if err != nil {
		return only, fmt.Errorf("installing %s: %w", dest, err)
	}
	if commit == nil {
		return "", nil
	}
	if err := commit(); err != nil {
		err = fmt.Errorf("installing %s: %w", dest, err)
		if old == "" {
			// Back where the caller deletes it from, so that dest is free.
			if back := os.Rename(dest, staged); back != nil {
				return "", fmt.Errorf("%w; the new app is still there: %w", err, back)
			}
			if theirs := check(staged); theirs != nil {
				if _, back := files.Replace(staged, dest, exchange); back != nil {
					only := keep(staged)
					return only, fmt.Errorf("%w; %w; it is now at %s: %w", err, theirs, only, back)
				}
			}
			return "", err
		}
		spare, only, back := replaceOurs(old, dest, check, keep)
		if back != nil {
			if only == "" {
				spare = keep(spare) // dest holds something else, so the app stays where it is
			} else {
				spare = filepath.Join(filepath.Dir(only), filepath.Base(spare)) // moved with it
			}
			return spare, fmt.Errorf("%w; the previous app is at %s: %w", err, spare, back)
		}
		return "", err
	}
	return "", nil
}

// discard deletes a directory of apps that are of no more use. One staged in is
// renamed first: cut short, this leaves part of an app, which the sweep of the
// next install would otherwise take for one to put back.
func discard(dir string) error {
	if number, staged := strings.CutPrefix(filepath.Base(dir), buildPrefix); staged {
		old := filepath.Join(filepath.Dir(dir), oldPrefix+number)
		if err := os.Rename(dir, old); err != nil {
			return &Leftover{Path: dir, Err: err}
		}
		dir = old
	}
	if err := os.RemoveAll(dir); err != nil {
		return &Leftover{Path: dir, Err: err}
	}
	return nil
}

// RemoveBundle deletes a bundle CheckOwner found to be the app id's, or what is
// left of it. Another app that has taken its place since goes back. It is set aside
// first: one deleted only in part may have lost the Info.plist that says whose it
// is, and nothing could then claim the rest. What is left is a Leftover, and any
// other error means the bundle is still in place.
func RemoveBundle(bundle, id string) error {
	dir, err := os.MkdirTemp(filepath.Dir(bundle), oldPrefix)
	if err != nil {
		return err
	}
	aside := filepath.Join(dir, filepath.Base(bundle))
	if err := os.Rename(bundle, aside); err != nil {
		return errors.Join(err, os.Remove(dir))
	}
	if claim, err := checkOwnerAt(aside, bundle, id); claim != Ours && !errors.Is(err, ErrUnidentified) {
		if back := moveNew(aside, bundle); back != nil {
			return fmt.Errorf("%w; it is now at %s: %w", err, aside, back)
		}
		return errors.Join(err, os.Remove(dir))
	}
	return discard(dir)
}

// writeIcons puts the artwork in dest. Two names the volume takes for one, as
// it may when they differ in case or in how an accent is encoded, are an error:
// the second would silently replace the first.
func writeIcons(icons []files.File, dest string) error {
	if len(icons) == 0 {
		return nil
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	for _, icon := range icons {
		f, err := os.OpenFile(filepath.Join(dest, icon.Name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("artwork %s has the same name as another on this volume; rename one: %w", icon.Name, err)
		}
		if err != nil {
			return err
		}
		_, err = f.Write(icon.Body)
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	return nil
}

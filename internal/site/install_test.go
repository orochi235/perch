package site

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/files"
)

// putFile writes a file and the directories above it.
func putFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// putSite makes dir a built site whose front page is front.
func putSite(t *testing.T, dir, front string) {
	t.Helper()
	putFile(t, filepath.Join(dir, marker), "")
	putFile(t, filepath.Join(dir, "index.html"), front)
}

func wantFile(t *testing.T, path, want string) {
	t.Helper()
	if body, err := os.ReadFile(path); err != nil || string(body) != want {
		t.Errorf("%s is %q, %v, want %q", path, body, err, want)
	}
}

// withMoves replaces the moves an install makes until the test ends.
func withMoves(t *testing.T, ren, exch func(a, b string) error) {
	t.Helper()
	wasRename, wasExchange := rename, exchange
	rename, exchange = ren, exch
	t.Cleanup(func() { rename, exchange = wasRename, wasExchange })
}

// linkedSite has the pages the layout links to, so its links hold.
func linkedSite() *Site {
	s := pageOf("text\n")
	for _, url := range []string{"menubar/", "recipes/launchagent/"} {
		p := pageOf("text\n").pages[0]
		p.URL = url
		s.pages = append(s.pages, p)
	}
	return s
}

func unsupported(_, _ string) error { return errors.ErrUnsupported }

// swapWays runs a test with the system's own exchange, and with the renames a
// volume without one gets.
func swapWays(t *testing.T, test func(t *testing.T)) {
	t.Run("exchange", test)
	t.Run("renames", func(t *testing.T) {
		withMoves(t, files.Place, unsupported)
		test(t)
	})
}

func TestInstallReplacesABuildWhereverItIs(t *testing.T) {
	swapWays(t, func(t *testing.T) {
		parent := t.TempDir()
		built, out := filepath.Join(parent, "work", "new"), filepath.Join(parent, "_site")
		for _, front := range []string{"first", "second"} {
			putSite(t, built, front)
			if err := install(t.Context(), built, output{out, out}); err != nil {
				t.Fatal(err)
			}
			wantFile(t, filepath.Join(out, "index.html"), front)
			_ = os.RemoveAll(built)
		}
	})
}

// The previews take long enough to compile for someone to put files in out.
func TestInstallPutsBackADirectoryFilledSinceItWasChecked(t *testing.T) {
	swapWays(t, func(t *testing.T) {
		parent := t.TempDir()
		built, out := filepath.Join(parent, "work", "new"), filepath.Join(parent, "_site")
		putSite(t, built, "new")
		putFile(t, filepath.Join(out, "notes.md"), "mine")
		err := install(t.Context(), built, output{out, out})
		if err == nil || !strings.Contains(err.Error(), out+" is not empty and not a built site") {
			t.Errorf("install = %v, want %s refused", err, out)
		}
		if stranded := (*strandedError)(nil); errors.As(err, &stranded) {
			t.Errorf("the files are back, but install says to keep %s", stranded.work)
		}
		wantFile(t, filepath.Join(out, "notes.md"), "mine")
	})
}

// Both builds began while out was empty, and notes were saved there since.
func TestInstallWaitsForAnotherToPutBackWhatItDisplaced(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("no lock to wait for")
	}
	parent := t.TempDir()
	first, second, out := filepath.Join(parent, "a", "new"), filepath.Join(parent, "b", "new"), filepath.Join(parent, "_site")
	putSite(t, first, "first")
	putSite(t, second, "second")
	putFile(t, filepath.Join(out, "notes.md"), "mine")

	other := make(chan error, 1)
	began := false
	withMoves(t, func(from, to string) error {
		err := files.Place(from, to)
		if from == first && err == nil && !began { // the first is live, and not yet judged
			began = true
			go func() { other <- install(t.Context(), second, output{out, out}) }()
			select {
			case err := <-other:
				t.Errorf("the second install did not wait: %v", err)
				other <- err
			case <-time.After(200 * time.Millisecond):
			}
		}
		return err
	}, unsupported)

	for name, err := range map[string]error{"first": install(t.Context(), first, output{out, out}), "second": <-other} {
		if err == nil || !strings.Contains(err.Error(), "not a built site") {
			t.Errorf("the %s install = %v, want the notes refused", name, err)
		}
	}
	wantFile(t, filepath.Join(out, "notes.md"), "mine")
}

// The volume can turn read-only once the new site is live.
func TestInstallMovesNothingOnceTheNewSiteIsLive(t *testing.T) {
	parent := t.TempDir()
	built, out := filepath.Join(parent, "work", "new"), filepath.Join(parent, "_site")
	putSite(t, built, "new")
	putSite(t, out, "old")
	live := false
	withMoves(t, func(from, to string) error {
		if live {
			return errors.New("read-only file system")
		}
		err := files.Place(from, to)
		live = err == nil && to == out
		return err
	}, unsupported)
	if err := install(t.Context(), built, output{out, out}); err != nil {
		t.Errorf("install = %v for a site that is live", err)
	}
	wantFile(t, filepath.Join(out, "index.html"), "new")
}

// A server on out must never find it missing.
func TestInstallSwapsInOneStepWhereTheSystemCan(t *testing.T) {
	parent := t.TempDir()
	built, out := filepath.Join(parent, "work", "new"), filepath.Join(parent, "_site")
	putSite(t, built, "new")
	putSite(t, out, "old")
	if err := exchange(built, out); errors.Is(err, errors.ErrUnsupported) {
		t.Skip("no exchange on this volume")
	} else if err != nil {
		t.Fatal(err)
	}
	wantFile(t, filepath.Join(out, "index.html"), "new")
	wantFile(t, filepath.Join(built, "index.html"), "old")
}

// Another build can take out between the renames, and then neither this one nor
// the site it moved aside fits there.
func TestPublishKeepsTheOldSiteItCannotPutBack(t *testing.T) {
	parent, checkout := t.TempDir(), t.TempDir()
	out := filepath.Join(parent, "_site")
	putSite(t, out, "old")
	withMoves(t, func(from, to string) error {
		err := files.Place(from, to)
		if from == out {
			putSite(t, out, "another build's")
		}
		return err
	}, unsupported)

	s := linkedSite()
	if err := s.render(t.Context(), checkout); err != nil {
		t.Fatal(err)
	}
	err := s.publish(t.Context(), checkout, output{out, out})
	left, _ := filepath.Glob(out + ".tmp-*")
	if len(left) != 1 || err == nil || !strings.Contains(err.Error(), left[0]) {
		t.Fatalf("publish = %v with %v left, want the one directory named", err, left)
	}
	wantFile(t, filepath.Join(left[0], "new.old", "index.html"), "old")
}

func TestPublishKeepsFilesItCannotPutBack(t *testing.T) {
	parent, checkout := t.TempDir(), t.TempDir()
	out := filepath.Join(parent, "_site")
	putFile(t, filepath.Join(out, "notes.md"), "mine")
	swaps := 0
	withMoves(t, files.Place, func(a, b string) error {
		if swaps++; swaps > 1 {
			return errors.New("disk trouble")
		}
		aside := a + ".aside"
		return errors.Join(files.Place(a, aside), files.Place(b, a), files.Place(aside, b))
	})
	s := linkedSite()
	if err := s.render(t.Context(), checkout); err != nil {
		t.Fatal(err)
	}
	err := s.publish(t.Context(), checkout, output{out, out})
	left, _ := filepath.Glob(out + ".tmp-*")
	if len(left) != 1 || err == nil || !strings.Contains(err.Error(), left[0]) {
		t.Fatalf("publish = %v with %v left, want the one directory named", err, left)
	}
	wantFile(t, filepath.Join(left[0], "new", "notes.md"), "mine")
}

// Another account's site can be moved aside, but not its files deleted.
func TestPublishNamesWhatItCannotDelete(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can delete anything")
	}
	for name, fails := range map[string]bool{"a new site": false, "none": true} {
		t.Run(name, func(t *testing.T) {
			parent, checkout := t.TempDir(), t.TempDir()
			out := filepath.Join(parent, "_site")
			putSite(t, out, "old")
			withMoves(t, func(from, to string) error {
				if from == out || fails {
					putFile(t, filepath.Join(from, "locked", "page.html"), "")
					locked := filepath.Join(from, "locked")
					t.Cleanup(func() {
						found, _ := filepath.Glob(out + ".tmp-*/*/locked")
						for _, dir := range found {
							_ = os.Chmod(dir, 0o755)
						}
					})
					if err := os.Chmod(locked, 0o555); err != nil {
						t.Fatal(err)
					}
				}
				if fails {
					return errors.New("disk trouble")
				}
				return files.Place(from, to)
			}, func(_, _ string) error {
				if fails {
					return errors.New("disk trouble")
				}
				return errors.ErrUnsupported
			})
			s := linkedSite()
			if err := s.render(t.Context(), checkout); err != nil {
				t.Fatal(err)
			}
			err := s.publish(t.Context(), checkout, output{out, out})
			left, _ := filepath.Glob(out + ".tmp-*")
			if len(left) != 1 || err == nil || !strings.Contains(err.Error(), left[0]) {
				t.Fatalf("publish = %v with %v left, want the one directory named", err, left)
			}
			// Only a site that is in place comes with a bare Leftover.
			if _, live := err.(*Leftover); live == fails {
				t.Errorf("publish = %#v", err)
			}
			if body, err := os.ReadFile(filepath.Join(out, "index.html")); err != nil || (string(body) == "old") != fails {
				t.Errorf("the front page is %q, %v", body, err)
			}
		})
	}
}

// The output is empty for a moment, and what appears in it then is not the
// build's to replace, whatever it was that stood there before.
func TestInstallKeepsAFileMadeBetweenItsRenames(t *testing.T) {
	for name, c := range map[string]struct {
		put     func(out string) error
		appears int    // the move from out that the file follows
		left    string // where what stood there is then
	}{
		"a link moved aside": {func(out string) error { return os.Symlink("elsewhere", out) }, 1, "new.old"},
		"a file put back":    {func(out string) error { return os.WriteFile(out, []byte("mine"), 0o644) }, 2, "new.old"},
	} {
		t.Run(name, func(t *testing.T) {
			parent := t.TempDir()
			built, out := filepath.Join(parent, "work", "new"), filepath.Join(parent, "_site")
			putSite(t, built, "new")
			if err := c.put(out); err != nil {
				t.Fatal(err)
			}
			was, err := os.Lstat(out)
			if err != nil {
				t.Fatal(err)
			}
			from := 0
			withMoves(t, func(a, b string) error {
				err := files.Place(a, b)
				if a == out && err == nil {
					if from++; from == c.appears {
						putFile(t, out, "theirs")
					}
				}
				return err
			}, unsupported)
			err = install(t.Context(), built, output{out, out})
			stranded := (*strandedError)(nil)
			if !errors.As(err, &stranded) || stranded.work != filepath.Dir(built) {
				t.Fatalf("install = %v, want what it could not put back named", err)
			}
			wantFile(t, out, "theirs")
			if now, err := os.Lstat(filepath.Join(stranded.work, c.left)); err != nil || !os.SameFile(was, now) {
				t.Errorf("what stood there is not in %s: %v", stranded.work, err)
			}
		})
	}
}

// Ctrl-C can land in the moment out is empty, or before anything has moved.
func TestAStoppedInstallLeavesAWholeSite(t *testing.T) {
	why := errors.New("stopped")
	for name, c := range map[string]struct {
		theirs bool // files of the user's at out, to be put back
		want   string
	}{
		"replacing a site":   {false, "new"},
		"putting files back": {true, "mine"},
	} {
		t.Run(name, func(t *testing.T) {
			parent := t.TempDir()
			built, out := filepath.Join(parent, "work", "new"), filepath.Join(parent, "_site")
			putSite(t, built, "new")
			if c.theirs {
				putFile(t, filepath.Join(out, "index.html"), "mine")
			} else {
				putSite(t, out, "old")
			}
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			withMoves(t, func(a, b string) error {
				if a == out {
					cancel(why)
				}
				return files.Place(a, b)
			}, unsupported)
			if err := install(ctx, built, output{out, out}); (err != nil) != c.theirs || errors.Is(err, why) {
				t.Errorf("install = %v", err)
			}
			wantFile(t, filepath.Join(out, "index.html"), c.want)
		})
	}

	parent := t.TempDir()
	built, out := filepath.Join(parent, "work", "new"), filepath.Join(parent, "_site")
	putSite(t, built, "new")
	putSite(t, out, "old")
	unlock, _, err := files.LockDir(t.Context(), parent, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	ctx, cancel := context.WithCancelCause(t.Context())
	time.AfterFunc(100*time.Millisecond, func() { cancel(why) })
	if err := install(ctx, built, output{out, out}); !errors.Is(err, why) {
		t.Errorf("install waiting for another = %v, want the stop", err)
	}
	wantFile(t, filepath.Join(out, "index.html"), "old")
}

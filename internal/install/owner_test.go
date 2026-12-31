package install

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// soon fails a test whose f is still waiting on a pipe nothing writes to.
func soon(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() { defer close(done); f() }()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("still waiting on the pipe")
	}
}

// Both plists are read with the LaunchAgents lock held, so one that never ends
// would hold up every other install too. Whose it is cannot be told, so nothing
// may replace or remove it.
func TestAPipeForAPlistIsRefusedWithoutWaiting(t *testing.T) {
	pipe := func(path string) error { return syscall.Mkfifo(path, 0o600) }
	for name, put := range map[string]func(path string) error{
		"pipe": pipe,
		"link to a pipe": func(path string) error {
			return errors.Join(pipe(path+".pipe"), os.Symlink(path+".pipe", path))
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			agent := filepath.Join(dir, "dev.onto.menubar.plist")
			app := filepath.Join(dir, "onto.app")
			info := filepath.Join(app, "Contents", "Info.plist")
			if err := errors.Join(put(agent), os.MkdirAll(filepath.Dir(info), 0o755), put(info)); err != nil {
				t.Fatal(err)
			}
			soon(t, func() {
				if err := CheckAgent(agent, "dev.onto.menubar"); err == nil {
					t.Error("CheckAgent accepted it")
				}
				var unread *fs.PathError
				if _, err := AgentBundle(agent, dir); !errors.As(err, &unread) {
					t.Errorf("AgentBundle = %v, want an *fs.PathError", err)
				}
				if claim, err := CheckOwner(app, "dev.onto.menubar"); claim != Unknown || err == nil {
					t.Errorf("CheckOwner = %v, %v, want Unknown and why", claim, err)
				}
			})
		})
	}
}

// Replacing a plist takes no right to read it, so one that cannot be read has to
// be refused, unlike one that is only damaged or a link to nothing.
func TestCheckAgentTellsUnreadableFromDamaged(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads any file")
	}
	path := filepath.Join(t.TempDir(), "dev.onto.menubar.plist")
	if err := os.WriteFile(path, []byte("not a plist"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckAgent(path, "dev.onto.menubar"); err != nil {
		t.Errorf("damaged: %v, want it replaceable", err)
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	if err := CheckAgent(path, "dev.onto.menubar"); !errors.Is(err, fs.ErrPermission) {
		t.Errorf("unreadable: %v, want it refused", err)
	}
	if err := errors.Join(os.Remove(path), os.Symlink("gone", path)); err != nil {
		t.Fatal(err)
	}
	if err := CheckAgent(path, "dev.onto.menubar"); err != nil {
		t.Errorf("link to nothing: %v, want it replaceable", err)
	}
}

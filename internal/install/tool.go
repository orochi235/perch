package install

import (
	"os/exec"
	"syscall"
)

// grouped is a command that leads its own process group, so Ctrl-C in a
// terminal reaches perch alone, and perch decides what becomes of the command.
func grouped(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return c
}

//go:build !darwin

package proc

import (
	"time"

	"golang.org/x/sys/unix"
)

// perch is for macOS only. This is enough for the package to build elsewhere.

func awaitExit(pid int) time.Time {
	for unix.Waitid(unix.P_PID, pid, nil, unix.WEXITED|unix.WNOWAIT, nil) == unix.EINTR {
	}
	return time.Now()
}

func exitOf(int) (end time.Time, ended bool) { return time.Time{}, false }

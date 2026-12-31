package proc

import "syscall"

// started is a process known by its pid and when it started, since the pid alone
// may be another process's by the time it is signaled.
type started struct {
	pid  int
	sec  int64
	usec int32
}

func (p started) isRunning() bool {
	now, _, ok := running(p.pid)
	return ok && now == p
}

// family is a command and what it started, while it is being stopped: its process
// group, and every descendant seen since the stop began, whichever group each is
// in now. Parents are what lead to them, so one is looked for while its parent
// lives and remembered after. It is Family in Runtime.swift.
type family struct {
	group   int // 0 once it has been seen empty, and its number is free
	members map[started]bool
}

func newFamily(leader int) *family {
	f := &family{group: leader, members: map[started]bool{}}
	if p, _, ok := running(leader); ok {
		f.members[p] = true
	}
	return f
}

// look remembers the descendants there are now.
func (f *family) look() {
	var parents []started
	for p := range f.members {
		if p.isRunning() {
			parents = append(parents, p)
		}
	}
	for len(parents) > 0 {
		last := len(parents) - 1
		parent := parents[last]
		parents = parents[:last]
		for _, pid := range children(parent.pid) {
			if p, _, ok := running(pid); ok && !f.members[p] {
				f.members[p] = true
				parents = append(parents, p)
			}
		}
	}
}

// isRunning is for once the leader is reaped: until then it keeps the group.
func (f *family) isRunning() bool {
	if f.group != 0 && syscall.Kill(-f.group, 0) != nil {
		f.group = 0
	}
	if f.group != 0 {
		return true
	}
	for p := range f.members {
		if p.isRunning() {
			return true
		}
	}
	return false
}

func (f *family) signal(sig syscall.Signal) {
	f.look()
	// One that left the group is out of its reach. SIGKILL goes to each as well,
	// since one can leave between the two, and a second does no harm.
	for p := range f.members {
		if now, group, ok := running(p.pid); ok && now == p && (sig == syscall.SIGKILL || group != f.group) {
			_ = syscall.Kill(p.pid, sig)
		}
	}
	if f.group != 0 {
		_ = syscall.Kill(-f.group, sig)
	}
}

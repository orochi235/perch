package proc

import "syscall"

// started is a process known by its pid and when it started, since the pid alone
// may be another process's by the time it is signaled.
type started struct {
	pid int
	at  int64
}

type process struct {
	started
	parent, group int
}

// family is a command and what it started, while it is being stopped: its
// process group, and every descendant seen since the stop began, whichever group
// each is in now. It is Family in the emitted Runtime.swift, and a change there
// goes here too.
type family struct {
	group     int
	groupGone bool // so the pid may lead another group by now
	members   map[started]bool
}

// familyOf is made before the first signal, while parents are there to lead to
// their children.
func familyOf(leader int) *family { return &family{group: leader, members: map[started]bool{}} }

// look adds the descendants there are now, and returns the members still running.
func (f *family) look() []process {
	children := map[int][]process{}
	var running []process
	for _, p := range list() {
		// The leader is known by the group it leads, which an unrelated process
		// with its pid would not be in while the group lasts.
		if len(f.members) == 0 && p.pid == f.group && p.group == f.group {
			f.members[p.started] = true
		}
		if f.members[p.started] {
			running = append(running, p)
		} else {
			children[p.parent] = append(children[p.parent], p)
		}
	}
	for i := 0; i < len(running); i++ {
		for _, child := range children[running[i].pid] {
			f.members[child.started] = true
			running = append(running, child)
		}
	}
	return running
}

// ended is whether nothing of the family is left, once its leader is reaped.
func (f *family) ended() bool {
	f.groupGone = f.groupGone || syscall.Kill(-f.group, 0) != nil
	return len(f.look()) == 0 && f.groupGone
}

func (f *family) signal(sig syscall.Signal) {
	for _, p := range f.look() {
		// One that left the group is out of its reach. SIGKILL goes to each as
		// well, since one can leave between the two, and a second does no harm.
		if sig == syscall.SIGKILL || p.group != f.group {
			_ = syscall.Kill(p.pid, sig)
		}
	}
	if !f.groupGone {
		_ = syscall.Kill(-f.group, sig)
	}
}

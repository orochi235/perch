package proc

import "golang.org/x/sys/unix"

const zombie = 5 // SZOMB in sys/proc.h

// list is every process that has not ended. It is nil where the kernel will not
// say.
func list() []process {
	infos, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil
	}
	ps := make([]process, 0, len(infos))
	for i := range infos {
		p := &infos[i]
		if p.Proc.P_stat == zombie {
			continue
		}
		at := p.Proc.P_starttime
		ps = append(ps, process{
			started: started{pid: int(p.Proc.P_pid), at: at.Nano()},
			parent:  int(p.Eproc.Ppid),
			group:   int(p.Eproc.Pgid),
		})
	}
	return ps
}

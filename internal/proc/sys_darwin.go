package proc

import (
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// From <sys/wait.h>, <sys/proc.h>, <sys/proc_info.h> and <time.h>, which x/sys
// leaves out.
const (
	pPID           = 1
	wExited        = 0x4
	cldExited      = 1 // and killed and dumped after it; a stop is 5
	cldDumped      = 3
	sZombie        = 5
	callListPIDs   = 1
	listByParent   = 6
	callPIDRusage  = 9
	clockUptimeRaw = 8
)

// awaitExit returns when the child pid has ended, with the time it did, and
// leaves it to be reaped.
func awaitExit(pid int) time.Time {
	for {
		end, ended, err := waitExit(pid, 0)
		if ended || err != 0 && err != syscall.EINTR { // reaped meanwhile
			return end
		}
		// macOS answers for a stopped child too, and would at once again.
		time.Sleep(20 * time.Millisecond)
	}
}

// exitOf is when the child pid ended, if it has.
func exitOf(pid int) (end time.Time, ended bool) {
	end, ended, _ = waitExit(pid, syscall.WNOHANG)
	return end, ended
}

func waitExit(pid, options int) (end time.Time, ended bool, err syscall.Errno) {
	var info struct {
		signo, errno, code, pid int32
		_                       [28]int32
	}
	_, _, err = syscall.Syscall6(unix.SYS_WAITID, pPID, uintptr(pid), uintptr(unsafe.Pointer(&info)),
		uintptr(wExited|unix.WNOWAIT|options), 0, 0)
	if err != 0 || info.pid != int32(pid) || info.code < cldExited || info.code > cldDumped {
		return time.Now(), false, err
	}
	return exitTime(pid), true, 0
}

// exitTime is when a child not yet reaped ended by the kernel's account, or now
// when it does not say.
func exitTime(pid int) time.Time {
	var usage struct { // rusage_info_v0
		_    [11]uint64
		exit uint64 // in ticks of a clock that stops while the Mac sleeps, as Go's does
	}
	_, _, err := syscall.Syscall6(unix.SYS_PROC_INFO, callPIDRusage, uintptr(pid), 0, 0, uintptr(unsafe.Pointer(&usage)), 0)
	perSecond, sysctlErr := unix.SysctlUint64("hw.tbfrequency")
	var up unix.Timespec
	now := time.Now()
	clockErr := unix.ClockGettime(clockUptimeRaw, &up) // at once after now, to be the same moment
	if err != 0 || usage.exit == 0 || sysctlErr != nil || perSecond == 0 || clockErr != nil {
		return now
	}
	exit := time.Duration(float64(usage.exit) / float64(perSecond) * float64(time.Second))
	return now.Add(exit - time.Duration(up.Nano()))
}

// running is the process pid and its group, unless nothing runs under it. A zombie
// does not.
func running(pid int) (p started, group int, ok bool) {
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || info.Proc.P_stat == sZombie {
		return started{}, 0, false
	}
	at := info.Proc.P_starttime
	return started{pid, at.Sec, at.Usec}, int(info.Eproc.Pgid), true
}

// children is every process pid is the parent of. kern.proc has no such question,
// and reading its whole table takes longer than the poll that asks this.
func children(pid int) []int {
	const size = unsafe.Sizeof(int32(0))
	for room := 64; ; room *= 2 {
		pids := make([]int32, room)
		n, _, err := syscall.Syscall6(unix.SYS_PROC_INFO, callListPIDs, listByParent, uintptr(pid), 0,
			uintptr(unsafe.Pointer(&pids[0])), uintptr(room)*size)
		if err != 0 {
			return nil
		}
		// A full buffer may have left some out.
		if count := int(n / size); count < room {
			var out []int
			for _, pid := range pids[:count] {
				out = append(out, int(pid))
			}
			return out
		}
	}
}

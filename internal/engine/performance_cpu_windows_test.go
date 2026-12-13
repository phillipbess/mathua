package engine

import (
	"syscall"
	"time"
)

// Windows reports CPU durations in units of 100 ns, separate from wall time.
func cpuTime() (time.Duration, time.Duration) {
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		return 0, 0
	}
	var start, end, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(process, &start, &end, &kernel, &user); err != nil {
		return 0, 0
	}
	elapsed := func(f syscall.Filetime) time.Duration {
		ticks := uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime)
		return time.Duration(ticks) * 100 * time.Nanosecond
	}
	return elapsed(user), elapsed(kernel)
}

package spike

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel    = syscall.NewLazyDLL("kernel32.dll")
	counter   = kernel.NewProc("QueryPerformanceCounter")
	frequency = query(kernel.NewProc("QueryPerformanceFrequency"))
)

// These two synchronous calls each write a single LARGE_INTEGER.
func query(proc *syscall.LazyProc) int64 {
	var ticks int64
	ok, _, err := proc.Call(uintptr(unsafe.Pointer(&ticks)))
	if ok == 0 {
		panic(err)
	}
	return ticks
}

func stamp() int64 { return query(counter) }
func elapsed(start int64) time.Duration {
	delta := stamp() - start
	return time.Duration(delta/frequency)*time.Second +
		time.Duration(delta%frequency)*time.Second/time.Duration(frequency)
}

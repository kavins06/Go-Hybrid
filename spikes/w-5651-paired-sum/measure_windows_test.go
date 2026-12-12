package spike

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// GetProcessTimes returns cumulative kernel and user times in 100 ns units.
// Read once at each batch boundary, never on the first-answer path.
func cpuNS() int64 {
	h, err := syscall.GetCurrentProcess()
	if err != nil {
		panic(err)
	}
	var created, finished, k, u syscall.Filetime
	if err := syscall.GetProcessTimes(h, &created, &finished, &k, &u); err != nil {
		panic(err)
	}
	ticks := func(ft syscall.Filetime) int64 {
		return int64(ft.HighDateTime)<<32 | int64(ft.LowDateTime)
	}
	return (ticks(k) + ticks(u)) * 100
}

var readCycles = kernel.NewProc("QueryProcessCycleTime")

func processCycles() uint64 {
	h, err := syscall.GetCurrentProcess()
	if err != nil {
		panic(err)
	}
	var cycles uint64
	ok, _, err := readCycles.Call(uintptr(h), uintptr(unsafe.Pointer(&cycles)))
	if ok == 0 {
		panic(err)
	}
	return cycles
}

func TestMeasure(t *testing.T) {
	path := os.Getenv("PAIRED_CSV")
	if path == "" {
		t.Skip("set PAIRED_CSV to a new file for an uninstrumented benchmark")
	}
	old := runtime.GOMAXPROCS(3)
	t.Logf("QPC frequency %d Hz", frequency)
	defer runtime.GOMAXPROCS(old)
	c := proposed()
	if !c.valid() {
		t.Fatal("bad code")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	fmt.Fprintln(out, "pairs_per_shard,delay_ms,batch,order,strategy,trial,worker,ready_ns,joined_ns,batch_cpu_ns,batch_cycles")
	orders := [6][3]method{
		{direct, coded, doubled}, {doubled, coded, direct},
		{coded, doubled, direct}, {direct, doubled, coded},
		{doubled, direct, coded}, {coded, direct, doubled},
	}
	for _, size := range []int{32768, 1048576} {
		d, want := input(size)
		for _, pause := range []time.Duration{0, 6 * time.Millisecond} {
			// Warm all three workers and each method before collecting data.
			for id := range 3 {
				for m := range 3 {
					if sum, _ := trial(&c, method(m), d, id, pause); sum != want {
						t.Fatal("warm-up", m)
					}
				}
			}
			for batch := range 12 {
				for order, m := range orders[batch%len(orders)] {
					var samples [33]timing
					before := processCycles()
					start := cpuNS()
					for i := range samples {
						sum, tm := trial(&c, m, d, i%3, pause)
						if sum != want {
							t.Fatal(size, pause, batch, m, i, sum, want)
						}
						samples[i] = tm
					}
					cpu := cpuNS() - start
					cycles := processCycles() - before
					for i, v := range samples {
						fmt.Fprintf(out, "%d,%d,%d,%d,%s,%d,%d,%d,%d,", size, pause.Milliseconds(), batch, order, names[m], i, i%3, v.ready, v.joined)
						if i == 0 {
							fmt.Fprintf(out, "%d,%d", cpu, cycles)
						} else {
							fmt.Fprint(out, ",")
						}
						fmt.Fprintln(out)
					}
				}
			}
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}

//go:build !windows

package spike

import "time"

func stamp() time.Time                      { return time.Now() }
func elapsed(start time.Time) time.Duration { return time.Since(start) }

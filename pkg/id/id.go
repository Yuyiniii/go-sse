package id

import "sync/atomic"

var counter int64

// NextGlobalID returns a process-wide monotonically increasing ID.
func NextGlobalID() int64 {
	return atomic.AddInt64(&counter, 1)
}

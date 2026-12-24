package monitor

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestGoSafeRecoversPanic(t *testing.T) {
	var ran atomic.Bool
	done := make(chan struct{})
	GoSafe("test", func() {
		defer close(done)
		ran.Store(true)
		panic("token=should-not-crash")
	})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("goroutine did not finish")
	}
	if !ran.Load() {
		t.Fatal("function did not run")
	}
}

package monitor

import (
	"fmt"
	"os"
)

// Guard recovers a panic, logs a redacted summary, and keeps the process alive.
func Guard(scope string, fn func()) {
	defer func() {
		if rec := recover(); rec != nil {
			fmt.Fprintf(os.Stderr, "panic recovered in %s: %s\n", scope, Redact(fmt.Sprint(rec)))
		}
	}()
	fn()
}

// GoSafe starts a goroutine that recovers panics instead of crashing the process.
func GoSafe(scope string, fn func()) {
	go Guard(scope, fn)
}

package cmd

import (
	"sync"
	"time"
)

// progressInterval is how often to tell the user that work is still ongoing.
const progressInterval = 15 * time.Second

// reportProgress calls report at regular intervals, until the returned function is called.
func reportProgress(report func()) (stop func()) {
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(progressInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				report()
			case <-done:
				return
			}
		}
	}()
	return sync.OnceFunc(func() { close(done) })
}

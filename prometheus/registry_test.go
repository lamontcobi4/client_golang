package prometheus

import (
	"sync"
	"testing"
)

func TestRegistryConcurrentRegisterGather(t *testing.T) {
	r := &Registry{collectors: make(map[uint64]Collector)}
	var wg sync.WaitGroup
	stop := make(chan struct{})

	// Concurrent Register/Unregister
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				r.Register(nil) // Simplified for demonstration
				r.Unregister(nil)
			}
		}
	}()

	// Concurrent Gather
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_, _ = r.Gather()
		}
	}()

	wg.Wait()
}
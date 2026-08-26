package route

import (
	"sync"
	"testing"
)

func TestConcurrentPigRunsKeepReceiverRouteExclusive(t *testing.T) {
	coordinator := NewCoordinator()
	start := make(chan struct{})
	results := make(chan error, 2)
	var workers sync.WaitGroup
	for _, runID := range []string{"run-a", "run-b"} {
		workers.Add(1)
		go func(id string) {
			defer workers.Done()
			<-start
			_, err := coordinator.Reserve("receiver-route", id, 1)
			results <- err
		}(runID)
	}
	close(start)
	workers.Wait()
	close(results)
	succeeded := 0
	for err := range results {
		if err == nil {
			succeeded++
		}
	}
	if succeeded != 1 {
		t.Fatalf("expected one route owner, got %d successful reservations", succeeded)
	}
}

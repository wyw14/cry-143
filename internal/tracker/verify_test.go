package tracker

import (
	"testing"
	"time"
)

func TestOdometerRevisionInvalidatesProgressWindow(t *testing.T) {
	coordinator := NewCoordinator()
	coordinator.Observe("run-1", "station-b", "tracker-1", 80, time.Now().UTC())
	coordinator.Revise("run-1")
	if evidence := coordinator.Evidence("run-1", "station-b"); len(evidence) != 0 {
		t.Fatalf("odometer revision retained %d prior-generation observations", len(evidence))
	}
}

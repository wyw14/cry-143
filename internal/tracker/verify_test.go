package tracker

import (
	"testing"
	"time"
)

func TestStationClearanceBreaksOnTrackerGap(t *testing.T) {
	coordinator := NewCoordinator()
	start := time.Unix(1700000000, 0).UTC()
	coordinator.Observe("run-1", "station-b", "tracker-1", 80, start)
	coordinator.Observe("run-1", "station-b", "tracker-1", 90, start.Add(5*time.Minute))
	if coordinator.Clearance("run-1", "station-b", 90*time.Second) {
		t.Fatal("station clearance accepted a five minute tracking gap")
	}
}

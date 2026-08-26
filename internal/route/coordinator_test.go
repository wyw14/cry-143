package route

import (
	"sync"
	"testing"

	"github.com/wyw14/cry-143/internal/model"
)

// TestReserveSingleOwner races two upstream stations reserving the same route
// concurrently and asserts that exactly one wins the lease and the other is
// rejected. Before the fix the ownership check and the lease write were split
// across two critical sections by a dropped lock (a time.Sleep stand-in for
// inter-station handshaking), so both stations passed the check and then both
// overwrote owners[route]; both runs then entered the shared receiving
// segment and valve commands clobbered each other.
func TestReserveSingleOwner(t *testing.T) {
	const route = "main-station-a-station-c"
	c := NewCoordinator()

	leases := make([]model.RouteLease, 2)
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			runID := "run-a"
			if idx == 1 {
				runID = "run-b"
			}
			leases[idx], errs[idx] = c.Reserve(route, runID, int64(idx+1))
		}(i)
	}
	wg.Wait()

	wins := 0
	winnerIdx := -1
	for i, err := range errs {
		if err == nil {
			wins++
			winnerIdx = i
		}
	}
	if wins != 1 {
		t.Fatalf("expected exactly one winning reservation, got %d (errors=%v)", wins, errs)
	}
	if winnerIdx < 0 {
		t.Fatalf("no winner recorded despite win count %d", wins)
	}
	winner := leases[winnerIdx]
	if winner.RunID == "" || winner.Route != route {
		t.Fatalf("winner lease malformed: %+v", winner)
	}

	// Exactly one lease is recorded, owned by the winner.
	snap := Snapshot(c)
	if len(snap) != 1 {
		t.Fatalf("expected one lease in snapshot, got %d", len(snap))
	}
	if snap[0].RunID != winner.RunID {
		t.Fatalf("snapshot owner %s does not match winner %s", snap[0].RunID, winner.RunID)
	}

	// The owner may re-reserve its own route idempotently.
	if _, err := c.Reserve(route, winner.RunID, winner.Epoch+1); err != nil {
		t.Fatalf("owner re-reserve should be idempotent, got %v", err)
	}
	// A different run is still fenced out while the owner holds the lease.
	if _, err := c.Reserve(route, "run-c", 99); err == nil {
		t.Fatal("third run must not reserve an owned route")
	}

	// Release hands the route back; the waiting run may now reserve.
	c.Release(route, winner.RunID)
	if _, err := c.Reserve(route, "run-c", 3); err != nil {
		t.Fatalf("run-c should reserve after release, got %v", err)
	}
}

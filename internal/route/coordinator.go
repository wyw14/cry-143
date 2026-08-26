package route

import (
	"fmt"
	"github.com/wyw14/cry-143/internal/model"
	"time"
)

// Reserve fences a route to a single run so that only one pig at a time may
// enter the shared receiving segment. The ownership check and the lease write
// happen inside one critical section: the previous implementation dropped the
// lock between them (a time.Sleep stand-in for inter-station handshaking),
// which let two upstream stations pass the check concurrently and then both
// overwrite owners[route]. The loser of the race still returned success, so
// both runs entered the receiver and valve commands clobbered each other.
//
// The check and the write must be atomic. The waiting run is rejected and
// stays parked until the active run calls Release.
func (c *Coordinator) Reserve(route, runID string, epoch int64) (model.RouteLease, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if owner, ok := c.owners[route]; ok && owner.RunID != runID {
		return model.RouteLease{}, fmt.Errorf("route owned by %s", owner.RunID)
	}
	lease := model.RouteLease{Route: route, RunID: runID, Epoch: epoch, AcquiredAt: time.Now().UTC()}
	c.owners[route] = lease
	return lease, nil
}
func (c *Coordinator) Release(route, runID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if owner, ok := c.owners[route]; ok && owner.RunID == runID {
		delete(c.owners, route)
		delete(c.progress, runID)
	}
}

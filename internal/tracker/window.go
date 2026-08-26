package tracker

import "time"

func (c *Coordinator) Clearance(runID, station string, maxGap time.Duration) bool {
	points := c.Evidence(runID, station)
	if len(points) < 2 {
		return false
	}
	// A passage window is only continuous when every observation belongs to the
	// same tracking generation AND no gap between adjacent observations exceeds
	// maxGap. The generation guard rejects stale evidence left over from a
	// tracking revision; the gap guard rejects a tracker that dropped mid-station
	// and resurfaced downstream with a hole in the trajectory. Either break
	// forces a ReviseTracking so the operator must rebuild a continuous proof
	// from a fresh generation rather than reusing evidence with a gap in it.
	for i := 1; i < len(points); i++ {
		if points[i].Generation != points[0].Generation {
			return false
		}
		gap := points[i].At.Sub(points[i-1].At)
		if maxGap > 0 && gap > maxGap {
			return false
		}
	}
	return true
}

package launcher

import (
	"fmt"
	"github.com/wyw14/cry-143/internal/model"
)

func (c *Controller) BeginClosure(runID string, epoch int64) {
	c.mu.Lock()
	c.current = model.CommandReceipt{RunID: runID, Command: "closure", Epoch: epoch, At: timeNow()}
	c.mu.Unlock()
}
// ConfirmClosure binds a closure proof to the current round. A receipt that
// belongs to an earlier (e.g. timed-out) attempt carries the previous epoch and
// must be rejected, otherwise pressure would be authorized while the new lock
// pin of the retried round is still moving. Only the current round's complete
// lock-down proof may establish pressure.
func (c *Controller) ConfirmClosure(receipt model.CommandReceipt) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if receipt.RunID != c.current.RunID ||
		receipt.Command != c.current.Command ||
		receipt.Epoch != c.current.Epoch ||
		!receipt.Accepted {
		return fmt.Errorf("closure proof rejected")
	}
	c.pressure.Authorize()
	return nil
}
func (c *Controller) CanLaunch(receipt model.CommandReceipt) bool {
	c.mu.Lock()
	current := c.current
	c.mu.Unlock()
	if receipt.RunID != current.RunID ||
		receipt.Command != current.Command ||
		receipt.Epoch != current.Epoch {
		return false
	}
	// Pass the current round's epoch as the expected value so a stale proof
	// from a prior attempt cannot satisfy the permit gateway.
	return c.permits.AllowReceive(receipt.RunID, receipt, current.Epoch) && c.pressure.CanPressurize(receipt)
}
func (c *Controller) Current() model.CommandReceipt {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current
}

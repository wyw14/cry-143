package launcher

import (
	"testing"

	"github.com/wyw14/cry-143/internal/model"
	"github.com/wyw14/cry-143/internal/permit"
	"github.com/wyw14/cry-143/internal/pressure"
)

func TestLauncherRetryRequiresCurrentClosureProof(t *testing.T) {
	controller := NewController(pressure.NewController(), permit.NewEvaluator())
	controller.BeginClosure("run-1", 1)
	controller.BeginClosure("run-1", 2)
	stale := model.CommandReceipt{RunID: "run-1", Command: "closure", Epoch: 1, Accepted: true}
	if err := controller.ConfirmClosure(stale); err == nil {
		t.Fatal("launcher accepted closure proof from the prior command epoch")
	}
}

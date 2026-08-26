package service

import "testing"

func TestRecoveryLoadsRouteFencingBeforeRepressurization(t *testing.T) {
	plan := NewRecoveryPlan()
	if err := plan.Complete(RecoveryJournal); err != nil {
		t.Fatal(err)
	}
	if err := plan.Complete(RecoveryRuns); err != nil {
		t.Fatal(err)
	}
	if plan.Ready(RecoveryPressure) {
		t.Fatal("pressure recovery became ready before route fencing and permits")
	}
}

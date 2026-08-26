package launcher

import (
	"errors"
	"testing"
)

func TestLaunchResultPreservesKickerValveTimeout(t *testing.T) {
	err := CombineLaunchResults(errors.New("kicker valve timeout"), nil)
	if err == nil {
		t.Fatal("launch result discarded the kicker valve timeout")
	}
}

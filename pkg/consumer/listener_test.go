package consumer

import (
	"testing"
)

func TestRebalanceListenerHooks(t *testing.T) {
	revokedCount := 0
	assignedCount := 0

	listener := &DefaultRebalanceListener{
		OnRevoked: func(revoked []int32) {
			revokedCount = len(revoked)
		},
		OnAssigned: func(assigned []int32) {
			assignedCount = len(assigned)
		},
	}

	listener.OnPartitionsRevoked([]int32{0, 1})
	listener.OnPartitionsAssigned([]int32{2, 3, 4})

	if revokedCount != 2 {
		t.Errorf("expected 2 revoked partitions, got %d", revokedCount)
	}
	if assignedCount != 3 {
		t.Errorf("expected 3 assigned partitions, got %d", assignedCount)
	}
}

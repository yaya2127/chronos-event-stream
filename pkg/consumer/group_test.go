package consumer

import (
	"testing"
)

func TestGroupCoordinatorJoinLeave(t *testing.T) {
	gc := NewGroupCoordinator("payment-processors")
	gc.RegisterMember("c_1")

	if gc.LeaderID != "c_1" {
		t.Errorf("expected c_1 as leader, got %s", gc.LeaderID)
	}
	if gc.GenerationID != 1 {
		t.Errorf("expected gen 1, got %d", gc.GenerationID)
	}

	gc.RegisterMember("c_2")
	if gc.GenerationID != 2 {
		t.Errorf("expected gen 2, got %d", gc.GenerationID)
	}

	gc.LeaveGroup("c_1")
	if gc.LeaderID != "c_2" {
		t.Errorf("expected c_2 promoted to leader, got %s", gc.LeaderID)
	}
}

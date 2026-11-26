package cluster

import (
	"testing"
)

func TestISRTracker_HighWatermark(t *testing.T) {
	tracker := NewISRTracker("broker-01", 100)
	tracker.inSyncNodes["broker-02"] = true

	offsets := map[string]uint64{
		"broker-01": 500,
		"broker-02": 450,
	}

	hw := tracker.UpdateHighWatermark(offsets)
	if hw != 450 {
		t.Errorf("expected HW=450, got %d", hw)
	}

	em := NewElectionManager(tracker)
	leader, err := em.ElectLeader([]string{"broker-03", "broker-02"})
	if err != nil || leader != "broker-02" {
		t.Fatalf("expected broker-02 to be elected, got %s (err: %v)", leader, err)
	}
}

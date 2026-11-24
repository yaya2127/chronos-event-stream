package consumer

import (
	"testing"
	"time"
)

func TestHeartbeatEviction(t *testing.T) {
	gc := NewGroupCoordinator("analytics")
	gc.RegisterMember("worker_1")

	tracker := NewHeartbeatTracker(gc, 50*time.Millisecond, 20*time.Millisecond)
	evictedCh := make(chan string, 1)

	tracker.StartSweep(func(id string) {
		evictedCh <- id
	})
	defer tracker.Stop()

	select {
	case id := <-evictedCh:
		if id != "worker_1" {
			t.Errorf("expected worker_1 evicted, got %s", id)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("timeout waiting for member eviction")
	}
}

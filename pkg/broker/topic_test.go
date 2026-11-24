package broker

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestTopicPublishAndKeyAffinity(t *testing.T) {
	tmpDir := t.TempDir()
	topic, err := NewTopic("user-events", 3, tmpDir, 1024*1024)
	if err != nil {
		t.Fatalf("failed to init topic: %v", err)
	}

	// Keyed record must always route to the same partition
	key := []byte("user_1001")
	p1 := topic.RoutePartition(key)
	p2 := topic.RoutePartition(key)

	if p1 != p2 {
		t.Errorf("key routing inconsistent: %d vs %d", p1, p2)
	}

	rec := protocol.NewRecord(key, []byte("logged_in"))
	partID, off, err := topic.Publish(rec)
	if err != nil {
		t.Fatalf("publish failed: %v", err)
	}
	if partID != p1 {
		t.Errorf("expected partition %d, got %d", p1, partID)
	}
	if off != 0 {
		t.Errorf("expected offset 0, got %d", off)
	}
}

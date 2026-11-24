package storage

import (
	"testing"
	"time"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestRetentionPolicy(t *testing.T) {
	tmpDir := t.TempDir()
	part, _ := NewPartition(tmpDir, "metrics", 0, 50)
	defer part.Close()

	// Append enough to force 2 segments
	for i := 0; i < 4; i++ {
		part.Append(protocol.NewRecord([]byte("k"), []byte("payload")))
	}

	if len(part.segments) < 2 {
		t.Fatalf("expected at least 2 segments, got %d", len(part.segments))
	}

	// Prune with 0s maxAge -> should prune old non-active segments
	pruned, err := part.PruneRetention(RetentionPolicy{MaxAge: 1 * time.Nanosecond})
	if err != nil {
		t.Fatalf("PruneRetention failed: %v", err)
	}
	if pruned == 0 {
		t.Errorf("expected at least 1 pruned segment")
	}
}

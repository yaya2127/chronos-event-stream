package storage

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestPartitionRolling(t *testing.T) {
	tmpDir := t.TempDir()
	part, err := NewPartition(tmpDir, "sensor-data", 0, 100) // very small maxSegBytes to force roll
	if err != nil {
		t.Fatalf("failed to init partition: %v", err)
	}
	defer part.Close()

	for i := 0; i < 5; i++ {
		rec := protocol.NewRecord([]byte("dev_1"), []byte("data_payload_string"))
		_, err := part.Append(rec)
		if err != nil {
			t.Fatalf("append failed at %d: %v", i, err)
		}
	}

	if len(part.segments) <= 1 {
		t.Errorf("expected partition to roll into multiple segments, got %d", len(part.segments))
	}
}

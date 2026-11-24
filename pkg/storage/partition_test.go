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

func TestPartitionReadRecords(t *testing.T) {
	tmpDir := t.TempDir()
	part, _ := NewPartition(tmpDir, "orders", 0, 1024*1024)
	defer part.Close()

	for i := 0; i < 10; i++ {
		rec := protocol.NewRecord([]byte("k"), []byte("v"))
		part.Append(rec)
	}

	recs, err := part.ReadRecords(0, 5)
	if err != nil {
		t.Fatalf("ReadRecords failed: %v", err)
	}
	if len(recs) != 5 {
		t.Errorf("expected 5 records, got %d", len(recs))
	}
	if recs[0].Offset != 0 || recs[4].Offset != 4 {
		t.Errorf("unexpected record offset range: %d to %d", recs[0].Offset, recs[4].Offset)
	}
}

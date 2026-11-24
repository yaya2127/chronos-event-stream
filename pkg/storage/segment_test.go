package storage

import (
	"bytes"
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestSegmentAppendAndRead(t *testing.T) {
	tmpDir := t.TempDir()
	seg, err := NewSegment(tmpDir, 0, 1024*1024)
	if err != nil {
		t.Fatalf("failed to create segment: %v", err)
	}
	defer seg.Close()

	rec1 := protocol.NewRecord([]byte("k1"), []byte("v1"))
	off1, err := seg.Append(rec1)
	if err != nil {
		t.Fatalf("failed to append rec1: %v", err)
	}

	if off1 != 0 {
		t.Errorf("expected offset 0, got %d", off1)
	}

	rec2 := protocol.NewRecord([]byte("k2"), []byte("v2"))
	off2, err := seg.Append(rec2)
	if err != nil {
		t.Fatalf("failed to append rec2: %v", err)
	}
	if off2 != 1 {
		t.Errorf("expected offset 1, got %d", off2)
	}

	readRec, err := seg.ReadAt(0)
	if err != nil {
		t.Fatalf("failed to read offset 0: %v", err)
	}
	if !bytes.Equal(readRec.Key, []byte("k1")) {
		t.Errorf("expected key k1, got %s", readRec.Key)
	}
}

package storage

import (
	"os"
	"testing"
	"time"
)

func TestWAL_BatchFsync(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "chronos-wal-*.log")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	wal := NewWAL(tmpFile, WALConfig{
		Durability:    DurabilityBatchFsync,
		FsyncInterval: 5 * time.Millisecond,
	})

	for i := 0; i < 100; i++ {
		if err := wal.WriteRecord([]byte("record data line\n")); err != nil {
			t.Fatalf("failed to write record: %v", err)
		}
	}

	time.Sleep(20 * time.Millisecond)
	if err := wal.Close(); err != nil {
		t.Fatalf("failed to close WAL: %v", err)
	}
}

package storage

import (
	"os"
	"testing"
	"time"
)

func BenchmarkWAL_WriteBatchFsync(b *testing.B) {
	tmpFile, _ := os.CreateTemp("", "bench-wal-*.log")
	defer os.Remove(tmpFile.Name())
	wal := NewWAL(tmpFile, WALConfig{Durability: DurabilityBatchFsync, FsyncInterval: 10 * time.Millisecond})
	data := []byte("stream-benchmark-telemetry-entry-64-bytes-long-padding-buffer-here")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = wal.WriteRecord(data)
	}
	_ = wal.Close()
}

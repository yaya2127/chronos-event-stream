package storage

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func BenchmarkSimultaneousProduceConsume(b *testing.B) {
	tmpDir := b.TempDir()
	part, err := NewPartition(tmpDir, "e2e-bench", 0, 128*1024*1024)
	if err != nil {
		b.Fatalf("failed to init partition: %v", err)
	}
	defer part.Close()

	rec := protocol.NewRecord([]byte("key"), []byte("payload"))

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			off, _ := part.Append(rec)
			_, _ = part.ReadRecords(off, 1)
		}
	})
}

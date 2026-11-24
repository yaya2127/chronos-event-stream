package storage

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func BenchmarkPartitionAppend(b *testing.B) {
	tmpDir := b.TempDir()
	part, err := NewPartition(tmpDir, "bench-topic", 0, 64*1024*1024)
	if err != nil {
		b.Fatalf("failed to init partition: %v", err)
	}
	defer part.Close()

	rec := protocol.NewRecord([]byte("device_id_8941"), []byte(`{"metric": "cpu", "usage": 44.2}`))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = part.Append(rec)
	}
}

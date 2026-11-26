package storage

import (
	"bytes"
	"context"
	"os"
	"testing"
)

func BenchmarkTieredBackend_Upload(b *testing.B) {
	tmpDir, _ := os.MkdirTemp("", "bench-tiered-*")
	defer os.RemoveAll(tmpDir)
	backend := NewLocalTieredBackend(tmpDir)
	ctx := context.Background()
	data := make([]byte, 1024)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = backend.UploadSegment(ctx, "bench", 0, uint64(i), bytes.NewReader(data))
	}
}

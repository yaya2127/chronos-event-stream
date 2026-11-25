package storage

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func BenchmarkRingBufferPushGet(b *testing.B) {
	rb := NewRingBuffer(10000)
	rec := protocol.NewRecord([]byte("key"), []byte("value"))
	rec.Offset = 100

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			rb.Push(rec)
			_, _ = rb.Get(100)
		}
	})
}

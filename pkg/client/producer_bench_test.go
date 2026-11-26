package client

import (
	"testing"
	"time"
)

func BenchmarkAsyncProducer_Send(b *testing.B) {
	p := NewAsyncProducer(ProducerConfig{
		BatchSize: 500,
		LingerMs:  10 * time.Millisecond,
	})
	defer p.Close()
	data := []byte("benchmark-record-payload")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Send(data)
	}
}

package consumer

import (
	"context"
	"testing"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/broker"
)

func BenchmarkConsumerPoll(b *testing.B) {
	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: b.TempDir(), MaxSegmentBytes: 10 * 1024 * 1024},
	}
	brk := broker.NewBroker(cfg)
	brk.CreateTopic("bench-poll", 1)

	for i := 0; i < 1000; i++ {
		brk.Produce("bench-poll", []byte("k"), []byte("payload"))
	}

	store := NewOffsetStore()
	c := NewConsumer(brk, store, ConsumerConfig{
		GroupID:    "bench-group",
		Topics:     []string{"bench-poll"},
		AutoCommit: false,
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = c.Poll(context.Background(), 100)
	}
}

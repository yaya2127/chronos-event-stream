package consumer

import (
	"context"
	"testing"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/broker"
)

func TestConsumerPolling(t *testing.T) {
	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: t.TempDir(), MaxSegmentBytes: 1024 * 1024},
	}
	b := broker.NewBroker(cfg)
	b.CreateTopic("orders-stream", 1)

	b.Produce("orders-stream", []byte("id_1"), []byte("created"))
	b.Produce("orders-stream", []byte("id_2"), []byte("fulfilled"))

	store := NewOffsetStore()
	c := NewConsumer(b, store, ConsumerConfig{
		GroupID:    "order-service",
		ConsumerID: "c-1",
		Topics:     []string{"orders-stream"},
		AutoCommit: true,
	})

	recs, err := c.Poll(context.Background(), 10)
	if err != nil {
		t.Fatalf("poll failed: %v", err)
	}
	if len(recs) != 2 {
		t.Fatalf("expected 2 records, got %d", len(recs))
	}

	// Next poll should yield 0 records because offset auto-committed to 2
	recs2, _ := c.Poll(context.Background(), 10)
	if len(recs2) != 0 {
		t.Errorf("expected 0 new records, got %d", len(recs2))
	}
}

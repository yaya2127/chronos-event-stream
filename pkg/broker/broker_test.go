package broker

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/config"
)

func TestBrokerProduceFetch(t *testing.T) {
	cfg := &config.Config{
		Storage: config.StorageConfig{
			DataDir:         t.TempDir(),
			MaxSegmentBytes: 1024 * 1024,
		},
	}
	b := NewBroker(cfg)
	_, err := b.CreateTopic("telemetry", 2)
	if err != nil {
		t.Fatalf("failed to create topic: %v", err)
	}

	partID, off, err := b.Produce("telemetry", []byte("sensor_1"), []byte("temp:21C"))
	if err != nil {
		t.Fatalf("produce failed: %v", err)
	}

	records, hwm, err := b.Fetch("telemetry", partID, off, 10)
	if err != nil {
		t.Fatalf("fetch failed: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	if string(records[0].Value) != "temp:21C" {
		t.Errorf("value mismatch: %s", string(records[0].Value))
	}
	if hwm != off+1 {
		t.Errorf("expected hwm %d, got %d", off+1, hwm)
	}
}

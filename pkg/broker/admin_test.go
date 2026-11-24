package broker

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/config"
)

func TestAdminListTopics(t *testing.T) {
	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: t.TempDir(), MaxSegmentBytes: 1024 * 1024},
	}
	b := NewBroker(cfg)
	b.CreateTopic("topic-A", 2)
	b.CreateTopic("topic-B", 4)

	topics := b.ListTopics()
	if len(topics) != 2 {
		t.Errorf("expected 2 topics, got %d", len(topics))
	}
}

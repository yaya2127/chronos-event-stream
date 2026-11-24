package consumer

import (
	"context"
	"sync"
	"time"

	"github.com/yaya2127/chronos-event-stream/pkg/broker"
	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type ConsumerConfig struct {
	GroupID       string
	ConsumerID    string
	Topics        []string
	AutoCommit    bool
	CommitInterval time.Duration
}

type Consumer struct {
	broker      *broker.Broker
	cfg         ConsumerConfig
	offsetStore *OffsetStore
	partitions  map[string][]int32
	mu          sync.Mutex
}

func NewConsumer(b *broker.Broker, store *OffsetStore, cfg ConsumerConfig) *Consumer {
	return &Consumer{
		broker:      b,
		cfg:         cfg,
		offsetStore: store,
		partitions:  make(map[string][]int32),
	}
}

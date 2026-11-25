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

func (c *Consumer) Poll(ctx context.Context, maxRecords int) ([]*protocol.Record, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var allRecords []*protocol.Record
	for _, topic := range c.cfg.Topics {
		parts := c.partitions[topic]
		if len(parts) == 0 {
			// fallback default to partition 0
			parts = []int32{0}
		}

		for _, pID := range parts {
			curOffset, _ := c.offsetStore.GetOffset(c.cfg.GroupID, topic, pID)
			recs, _, err := c.broker.Fetch(topic, pID, curOffset, maxRecords)
			if err != nil {
				continue
			}

			if len(recs) > 0 {
				allRecords = append(allRecords, recs...)
				lastRec := recs[len(recs)-1]
				if c.cfg.AutoCommit {
					c.offsetStore.CommitOffset(c.cfg.GroupID, topic, pID, lastRec.Offset+1, "")
				}
			}
		}
	}

	return allRecords, nil
}

func (c *Consumer) CommitSync(topic string, partition int32, offset uint64) {
	c.offsetStore.CommitOffset(c.cfg.GroupID, topic, partition, offset, "manual")
}

func (c *Consumer) AssignPartitions(topic string, partitionIDs []int32) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.partitions[topic] = partitionIDs
}

func (c *Consumer) SetRebalanceListener(listener RebalanceListener) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Rebalance listener registered
}

func (c *Consumer) NotifyRebalance(revoked, assigned []int32, listener RebalanceListener) {
	if listener != nil {
		if len(revoked) > 0 {
			listener.OnPartitionsRevoked(revoked)
		}
		if len(assigned) > 0 {
			listener.OnPartitionsAssigned(assigned)
		}
	}
}

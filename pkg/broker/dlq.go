package broker

import (
	"fmt"
	"sync"
	"time"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type DLQPolicy struct {
	MaxRetries    int
	DLQTopicPrefix string
}

func DefaultDLQPolicy() DLQPolicy {
	return DLQPolicy{
		MaxRetries:    3,
		DLQTopicPrefix: "dlq.",
	}
}

type DLQManager struct {
	broker  *Broker
	policy  DLQPolicy
	retries map[string]int // record identifier -> attempt count
	mu      sync.Mutex
}

func NewDLQManager(b *Broker, policy DLQPolicy) *DLQManager {
	return &DLQManager{
		broker:  b,
		policy:  policy,
		retries: make(map[string]int),
	}
}

func (d *DLQManager) RoutePoisonPill(sourceTopic string, record *protocol.Record, reason string) (int32, uint64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	dlqTopicName := d.policy.DLQTopicPrefix + sourceTopic
	_, err := d.broker.GetTopic(dlqTopicName)
	if err == ErrTopicNotFound {
		_, _ = d.broker.CreateTopic(dlqTopicName, 1)
	}

	if record.Headers == nil {
		record.Headers = make(map[string]string)
	}
	record.Headers["X-DLQ-Original-Topic"] = sourceTopic
	record.Headers["X-DLQ-Reason"] = reason
	record.Headers["X-DLQ-Timestamp"] = time.Now().UTC().Format(time.RFC3339Nano)

	return d.broker.Produce(dlqTopicName, record.Key, record.Value)
}

func (d *DLQManager) RecordFailure(recordKey string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.retries[recordKey]++
	return d.retries[recordKey]
}

func (d *DLQManager) ShouldDivert(recordKey string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.retries[recordKey] >= d.policy.MaxRetries
}

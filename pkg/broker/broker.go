package broker

import (
	"errors"
	"fmt"
	"sync"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

var (
	ErrTopicAlreadyExists = errors.New("topic already exists")
	ErrTopicNotFound      = errors.New("topic not found")
)

type Broker struct {
	cfg     *config.Config
	topics  map[string]*Topic
	mu      sync.RWMutex
}

func NewBroker(cfg *config.Config) *Broker {
	return &Broker{
		cfg:    cfg,
		topics: make(map[string]*Topic),
	}
}

func (b *Broker) CreateTopic(name string, partitions int32) (*Topic, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.topics[name]; exists {
		return nil, ErrTopicAlreadyExists
	}

	topic, err := NewTopic(name, partitions, b.cfg.Storage.DataDir, b.cfg.Storage.MaxSegmentBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create topic: %w", err)
	}

	b.topics[name] = topic
	return topic, nil
}

func (b *Broker) GetTopic(name string) (*Topic, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	t, exists := b.topics[name]
	if !exists {
		return nil, ErrTopicNotFound
	}
	return t, nil
}

func (b *Broker) Produce(topicName string, key, value []byte) (int32, uint64, error) {
	topic, err := b.GetTopic(topicName)
	if err != nil {
		return 0, 0, err
	}

	rec := protocol.NewRecord(key, value)
	return topic.Publish(rec)
}

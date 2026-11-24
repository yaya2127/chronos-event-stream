package broker

import (
	"sync"
	"time"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type ProducerConfig struct {
	BatchSize     int
	FlushInterval time.Duration
}

type Producer struct {
	broker *Broker
	cfg    ProducerConfig
	buffer []*protocol.Record
	mu     sync.Mutex
	stopCh chan struct{}
}

func NewProducer(broker *Broker, cfg ProducerConfig) *Producer {
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 100
	}
	if cfg.FlushInterval <= 0 {
		cfg.FlushInterval = 10 * time.Millisecond
	}

	p := &Producer{
		broker: broker,
		cfg:    cfg,
		buffer: make([]*protocol.Record, 0, cfg.BatchSize),
		stopCh: make(chan struct{}),
	}
	return p
}

func (p *Producer) Send(topic string, key, value []byte) (int32, uint64, error) {
	return p.broker.Produce(topic, key, value)
}

func (p *Producer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return nil
}

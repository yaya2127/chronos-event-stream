package client

import (
	"sync"
	"time"
)

type ProducerConfig struct {
	BatchSize   int
	LingerMs    time.Duration
	MaxInFlight int
}

type AsyncProducer struct {
	cfg      ProducerConfig
	buffer   [][]byte
	mu       sync.Mutex
	flushCh  chan struct{}
	stopCh   chan struct{}
}

func NewAsyncProducer(cfg ProducerConfig) *AsyncProducer {
	p := &AsyncProducer{
		cfg:      cfg,
		buffer:   make([][]byte, 0, cfg.BatchSize),
		flushCh:  make(chan struct{}, 1),
		stopCh:   make(chan struct{}),
	}
	go p.lingerLoop()
	return p
}

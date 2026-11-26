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

func (p *AsyncProducer) lingerLoop() {
	ticker := time.NewTicker(p.cfg.LingerMs)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.Flush()
		case <-p.flushCh:
			p.Flush()
		case <-p.stopCh:
			return
		}
	}
}

func (p *AsyncProducer) Send(data []byte) {
	p.mu.Lock()
	p.buffer = append(p.buffer, data)
	shouldFlush := len(p.buffer) >= p.cfg.BatchSize
	p.mu.Unlock()

	if shouldFlush {
		select {
		case p.flushCh <- struct{}{}:
		default:
		}
	}
}

func (p *AsyncProducer) Flush() [][]byte {
	p.mu.Lock()
	defer p.mu.Unlock()

	if len(p.buffer) == 0 {
		return nil
	}
	out := p.buffer
	p.buffer = make([][]byte, 0, p.cfg.BatchSize)
	return out
}

func (p *AsyncProducer) Close() {
	close(p.stopCh)
	p.Flush()
}

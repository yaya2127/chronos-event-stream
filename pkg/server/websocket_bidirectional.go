package server

import (
	"context"
	"net/http"
	"sync"
)

type DuplexTunnel struct {
	mu     sync.Mutex
	inCh   chan []byte
	outCh  chan []byte
	stopCh chan struct{}
}

func NewDuplexTunnel() *DuplexTunnel {
	return &DuplexTunnel{
		inCh:   make(chan []byte, 1024),
		outCh:  make(chan []byte, 1024),
		stopCh: make(chan struct{}),
	}
}

func (d *DuplexTunnel) Produce(msg []byte) bool {
	select {
	case d.inCh <- msg:
		return true
	default:
		return false // backpressure drop or buffer full
	}
}

func (d *DuplexTunnel) Consume(ctx context.Context) ([]byte, bool) {
	select {
	case msg := <-d.outCh:
		return msg, true
	case <-ctx.Done():
		return nil, false
	}
}

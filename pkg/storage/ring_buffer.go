package storage

import (
	"sync"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type RingBuffer struct {
	capacity int
	entries  []*protocol.Record
	head     int
	tail     int
	size     int
	mu       sync.RWMutex
}

func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = 1024
	}
	return &RingBuffer{
		capacity: capacity,
		entries:  make([]*protocol.Record, capacity),
	}
}

func (rb *RingBuffer) Push(rec *protocol.Record) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	rb.entries[rb.head] = rec
	rb.head = (rb.head + 1) % rb.capacity

	if rb.size < rb.capacity {
		rb.size++
	} else {
		rb.tail = (rb.tail + 1) % rb.capacity
	}
}

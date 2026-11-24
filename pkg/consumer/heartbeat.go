package consumer

import (
	"sync"
	"time"
)

type HeartbeatTracker struct {
	timeout  time.Duration
	interval time.Duration
	coord    *GroupCoordinator
	stopCh   chan struct{}
	mu       sync.Mutex
}

func NewHeartbeatTracker(coord *GroupCoordinator, timeout, interval time.Duration) *HeartbeatTracker {
	return &HeartbeatTracker{
		timeout:  timeout,
		interval: interval,
		coord:    coord,
		stopCh:   make(chan struct{}),
	}
}

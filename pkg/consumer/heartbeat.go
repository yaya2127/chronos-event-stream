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

func (ht *HeartbeatTracker) RecordHeartbeat(memberID string) {
	ht.coord.mu.Lock()
	defer ht.coord.mu.Unlock()

	if m, exists := ht.coord.Members[memberID]; exists {
		m.Heartbeat = time.Now()
	}
}

func (ht *HeartbeatTracker) StartSweep(onEvict func(memberID string)) {
	go func() {
		ticker := time.NewTicker(ht.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				ht.coord.mu.Lock()
				now := time.Now()
				var dead []string
				for id, m := range ht.coord.Members {
					if now.Sub(m.Heartbeat) > ht.timeout {
						dead = append(dead, id)
					}
				}
				for _, id := range dead {
					delete(ht.coord.Members, id)
					ht.coord.GenerationID++
				}
				ht.coord.mu.Unlock()

				for _, id := range dead {
					if onEvict != nil {
						onEvict(id)
					}
				}
			case <-ht.stopCh:
				return
			}
		}
	}()
}

func (ht *HeartbeatTracker) Stop() {
	close(ht.stopCh)
}

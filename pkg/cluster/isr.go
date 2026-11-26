package cluster

import (
	"sync"
)

type ISRTracker struct {
	mu           sync.RWMutex
	leaderID     string
	inSyncNodes  map[string]bool
	highWatermark uint64
	maxLagRecords uint64
}

func NewISRTracker(leaderID string, maxLag uint64) *ISRTracker {
	return &ISRTracker{
		leaderID:      leaderID,
		inSyncNodes:   map[string]bool{leaderID: true},
		maxLagRecords: maxLag,
	}
}

func (t *ISRTracker) UpdateHighWatermark(offsets map[string]uint64) uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()

	var minOffset uint64 = ^uint64(0)
	for node, offset := range offsets {
		if t.inSyncNodes[node] {
			if offset < minOffset {
				minOffset = offset
			}
		}
	}

	if minOffset != ^uint64(0) && minOffset > t.highWatermark {
		t.highWatermark = minOffset
	}
	return t.highWatermark
}

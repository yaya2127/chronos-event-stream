package consumer

import (
	"fmt"
	"sync"
	"time"
)

type OffsetEntry struct {
	Offset    uint64
	Timestamp time.Time
	Metadata  string
}

type OffsetStore struct {
	offsets map[string]*OffsetEntry
	mu      sync.RWMutex
}

func NewOffsetStore() *OffsetStore {
	return &OffsetStore{
		offsets: make(map[string]*OffsetEntry),
	}
}

func key(group, topic string, partition int32) string {
	return fmt.Sprintf("%s:%s:%d", group, topic, partition)
}

func (os *OffsetStore) CommitOffset(group, topic string, partition int32, offset uint64, metadata string) {
	os.mu.Lock()
	defer os.mu.Unlock()

	k := key(group, topic, partition)
	os.offsets[k] = &OffsetEntry{
		Offset:    offset,
		Timestamp: time.Now(),
		Metadata:  metadata,
	}
}

func (os *OffsetStore) GetOffset(group, topic string, partition int32) (uint64, bool) {
	os.mu.RLock()
	defer os.mu.RUnlock()

	k := key(group, topic, partition)
	entry, exists := os.offsets[k]
	if !exists {
		return 0, false
	}
	return entry.Offset, true
}

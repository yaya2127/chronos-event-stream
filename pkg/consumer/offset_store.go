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

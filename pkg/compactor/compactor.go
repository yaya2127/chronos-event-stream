package compactor

import "sync"

type LogCompactor struct {
	mu           sync.Mutex
	tombstones   map[string]struct{}
	retainedLogs map[string][]byte
}

func NewLogCompactor() *LogCompactor {
	return &LogCompactor{
		tombstones:   make(map[string]struct{}),
		retainedLogs: make(map[string][]byte),
	}
}

func (c *LogCompactor) Put(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if val == nil {
		c.tombstones[key] = struct{}{}
		delete(c.retainedLogs, key)
	} else {
		delete(c.tombstones, key)
		c.retainedLogs[key] = val
	}
}

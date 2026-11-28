package statestore

import (
	"sync"
)

type MemTable struct {
	mu   sync.RWMutex
	data map[string][]byte
	size int
}

func NewMemTable() *MemTable {
	return &MemTable{
		data: make(map[string][]byte),
	}
}

func (m *MemTable) Put(key, value []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := string(key)
	m.size += len(key) + len(value)
	m.data[k] = value
}

func (m *MemTable) Get(key []byte) ([]byte, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	val, ok := m.data[string(key)]
	return val, ok
}

func (m *MemTable) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = make(map[string][]byte)
	m.size = 0
}

package storage

import (
	"os"
	"sync"
	"time"
)

type DurabilityLevel int

const (
	DurabilityNone DurabilityLevel = iota
	DurabilityBatchFsync
	DurabilitySync
)

type WALConfig struct {
	Durability     DurabilityLevel
	FsyncInterval  time.Duration
	MaxBatchBytes  int
}

type WAL struct {
	file         *os.File
	cfg          WALConfig
	mu           sync.Mutex
	dirtyBytes   int
	lastFsync    time.Time
	stopCh       chan struct{}
}

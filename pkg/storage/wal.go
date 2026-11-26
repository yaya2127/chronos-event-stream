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

func NewWAL(file *os.File, cfg WALConfig) *WAL {
	w := &WAL{
		file:      file,
		cfg:       cfg,
		lastFsync: time.Now(),
		stopCh:    make(chan struct{}),
	}

	if cfg.Durability == DurabilityBatchFsync && cfg.FsyncInterval > 0 {
		go w.flusherLoop()
	}
	return w
}

func (w *WAL) flusherLoop() {
	ticker := time.NewTicker(w.cfg.FsyncInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.Fsync()
		case <-w.stopCh:
			return
		}
	}
}

func (w *WAL) WriteRecord(data []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, err := w.file.Write(data); err != nil {
		return err
	}
	w.dirtyBytes += len(data)

	if w.cfg.Durability == DurabilitySync {
		return w.file.Sync()
	}
	return nil
}

func (w *WAL) Fsync() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.dirtyBytes == 0 {
		return nil
	}
	err := w.file.Sync()
	if err == nil {
		w.dirtyBytes = 0
		w.lastFsync = time.Now()
	}
	return err
}

func (w *WAL) Close() error {
	close(w.stopCh)
	w.Fsync()
	return w.file.Close()
}

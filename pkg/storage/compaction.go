package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type Compactor struct {
	partition *Partition
	mu        sync.Mutex
}

func NewCompactor(p *Partition) *Compactor {
	return &Compactor{partition: p}
}

func (c *Compactor) ScanLatestOffsets() (map[string]uint64, error) {
	c.partition.mu.RLock()
	defer c.partition.mu.RUnlock()

	latestMap := make(map[string]uint64)
	for _, seg := range c.partition.segments {
		for off := seg.baseOffset; off < seg.nextOffset; off++ {
			rec, err := seg.ReadAt(off)
			if err != nil {
				continue
			}
			if len(rec.Key) > 0 {
				latestMap[string(rec.Key)] = rec.Offset
			}
		}
	}
	return latestMap, nil
}

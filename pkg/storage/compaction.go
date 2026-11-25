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

func (c *Compactor) CompactSegment(seg *Segment, latestMap map[string]uint64) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	tempPath := filepath.Join(seg.dir, fmt.Sprintf("compact_%d.tmp", seg.baseOffset))
	f, err := os.OpenFile(tempPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	retained := 0
	for off := seg.baseOffset; off < seg.nextOffset; off++ {
		rec, err := seg.ReadAt(off)
		if err != nil {
			continue
		}

		if len(rec.Key) > 0 {
			if latestOff, ok := latestMap[string(rec.Key)]; ok && latestOff > rec.Offset {
				continue // Superseded by newer record, skip
			}
		}

		encoded := rec.Encode()
		_, _ = f.Write(encoded)
		retained++
	}

	_ = os.Remove(tempPath)
	return retained, nil
}

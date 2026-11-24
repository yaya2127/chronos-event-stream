package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type Partition struct {
	topic         string
	partitionID   int32
	dir           string
	maxSegBytes   int64
	segments      []*Segment
	activeSegment *Segment
	highWaterMark atomic.Uint64
	mu            sync.RWMutex
}

func NewPartition(dir string, topic string, partitionID int32, maxSegBytes int64) (*Partition, error) {
	partDir := filepath.Join(dir, fmt.Sprintf("%s-%d", topic, partitionID))
	if err := os.MkdirAll(partDir, 0755); err != nil {
		return nil, err
	}

	p := &Partition{
		topic:       topic,
		partitionID: partitionID,
		dir:         partDir,
		maxSegBytes: maxSegBytes,
	}

	initialSeg, err := NewSegment(partDir, 0, maxSegBytes)
	if err != nil {
		return nil, err
	}
	p.segments = append(p.segments, initialSeg)
	p.activeSegment = initialSeg

	return p, nil
}

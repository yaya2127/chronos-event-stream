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

func (p *Partition) roll(newBaseOffset uint64) error {
	newSeg, err := NewSegment(p.dir, newBaseOffset, p.maxSegBytes)
	if err != nil {
		return err
	}
	p.segments = append(p.segments, newSeg)
	p.activeSegment = newSeg
	return nil
}

func (p *Partition) Append(record *protocol.Record) (uint64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.activeSegment.IsFull() {
		if err := p.roll(p.activeSegment.nextOffset); err != nil {
			return 0, err
		}
	}

	offset, err := p.activeSegment.Append(record)
	if err != nil {
		return 0, err
	}
	p.highWaterMark.Store(offset + 1)
	return offset, nil
}

func (p *Partition) AppendBatch(records []*protocol.Record) ([]uint64, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	offsets := make([]uint64, len(records))
	for i, r := range records {
		if p.activeSegment.IsFull() {
			if err := p.roll(p.activeSegment.nextOffset); err != nil {
				return nil, err
			}
		}
		off, err := p.activeSegment.Append(r)
		if err != nil {
			return nil, err
		}
		offsets[i] = off
		p.highWaterMark.Store(off + 1)
	}
	return offsets, nil
}

func (p *Partition) ReadRecords(startOffset uint64, maxRecords int) ([]*protocol.Record, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var result []*protocol.Record
	currentOffset := startOffset

	for _, seg := range p.segments {
		if currentOffset < seg.baseOffset || (currentOffset >= seg.nextOffset && seg.nextOffset > seg.baseOffset) {
			continue
		}

		for currentOffset < seg.nextOffset && len(result) < maxRecords {
			rec, err := seg.ReadAt(currentOffset)
			if err != nil {
				break
			}
			result = append(result, rec)
			currentOffset++
		}

		if len(result) >= maxRecords {
			break
		}
	}

	return result, nil
}

func (p *Partition) GetHighWaterMark() uint64 {
	return p.highWaterMark.Load()
}

func (p *Partition) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, seg := range p.segments {
		_ = seg.Close()
	}
	return nil
}

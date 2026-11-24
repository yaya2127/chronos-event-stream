package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type Segment struct {
	baseOffset uint64
	nextOffset uint64
	logFile    *os.File
	index      *Index
	dir        string
	maxBytes   int64
	size       int64
	mu         sync.RWMutex
}

func NewSegment(dir string, baseOffset uint64, maxBytes int64) (*Segment, error) {
	logPath := filepath.Join(dir, fmt.Sprintf("%020d.log", baseOffset))
	indexPath := filepath.Join(dir, fmt.Sprintf("%020d.index", baseOffset))

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	stat, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}

	idx, err := NewIndex(indexPath)
	if err != nil {
		f.Close()
		return nil, err
	}

	return &Segment{
		baseOffset: baseOffset,
		nextOffset: baseOffset,
		logFile:    f,
		index:      idx,
		dir:        dir,
		maxBytes:   maxBytes,
		size:       stat.Size(),
	}, nil
}

func (s *Segment) Append(record *protocol.Record) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	curOffset := s.nextOffset
	record.Offset = curOffset
	encoded := record.Encode()

	pos := s.size
	if err := s.index.Write(curOffset, uint64(pos)); err != nil {
		return 0, err
	}

	n, err := s.logFile.Write(encoded)
	if err != nil {
		return 0, err
	}

	s.size += int64(n)
	s.nextOffset++
	return curOffset, nil
}

func (s *Segment) ReadAt(offset uint64) (*protocol.Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	pos, err := s.index.Lookup(offset)
	if err != nil {
		return nil, err
	}

	buf := make([]byte, 4096)
	n, err := s.logFile.ReadAt(buf, int64(pos))
	if err != nil && n == 0 {
		return nil, err
	}

	record, _, err := protocol.DecodeRecord(buf[:n])
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (s *Segment) IsFull() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.size >= s.maxBytes
}

func (s *Segment) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_ = s.index.Close()
	return s.logFile.Close()
}

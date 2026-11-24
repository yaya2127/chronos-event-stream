package storage

import (
	"encoding/binary"
	"errors"
	"os"
	"sync"
)

var ErrIndexOutOfBounds = errors.New("offset not found in sparse index")

const EntrySize = 16 // 8 bytes offset + 8 bytes position

type IndexEntry struct {
	Offset   uint64
	Position uint64
}

type Index struct {
	file *os.File
	size int64
	mu   sync.RWMutex
}

func NewIndex(path string) (*Index, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	stat, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	return &Index{file: f, size: stat.Size()}, nil
}

func (idx *Index) Write(offset, position uint64) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	var buf [EntrySize]byte
	binary.BigEndian.PutUint64(buf[0:8], offset)
	binary.BigEndian.PutUint64(buf[8:16], position)

	n, err := idx.file.Write(buf[:])
	if err != nil {
		return err
	}
	idx.size += int64(n)
	return nil
}

func (idx *Index) Lookup(targetOffset uint64) (uint64, error) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()

	entries := idx.size / EntrySize
	if entries == 0 {
		return 0, ErrIndexOutOfBounds
	}

	low, high := int64(0), entries-1
	var bestPos uint64 = 0
	found := false

	for low <= high {
		mid := (low + high) / 2
		var buf [EntrySize]byte
		_, err := idx.file.ReadAt(buf[:], mid*EntrySize)
		if err != nil {
			return 0, err
		}
		off := binary.BigEndian.Uint64(buf[0:8])
		pos := binary.BigEndian.Uint64(buf[8:16])

		if off == targetOffset {
			return pos, nil
		}
		if off < targetOffset {
			bestPos = pos
			found = true
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	if found {
		return bestPos, nil
	}
	return 0, ErrIndexOutOfBounds
}

func (idx *Index) Close() error {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	return idx.file.Close()
}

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

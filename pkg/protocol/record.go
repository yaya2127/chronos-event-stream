package protocol

import (
	"errors"
	"time"
)

var (
	ErrCorruptRecord = errors.New("record CRC32 checksum mismatch")
	ErrShortBuffer   = errors.New("buffer too short to decode record")
)

const MagicByte byte = 0xCF

type Record struct {
	Offset    uint64
	Timestamp int64
	Key       []byte
	Value     []byte
	Headers   map[string]string
	CRC       uint32
}

func NewRecord(key, value []byte) *Record {
	return &Record{
		Timestamp: time.Now().UnixNano(),
		Key:       key,
		Value:     value,
		Headers:   make(map[string]string),
	}
}

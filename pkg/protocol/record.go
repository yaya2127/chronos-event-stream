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

import (
	"hash/crc32"
)

func (r *Record) ComputeCRC() uint32 {
	hasher := crc32.NewIEEE()
	var b [8]byte
	b[0] = byte(r.Offset >> 56)
	b[1] = byte(r.Offset >> 48)
	b[2] = byte(r.Offset >> 40)
	b[3] = byte(r.Offset >> 32)
	b[4] = byte(r.Offset >> 24)
	b[5] = byte(r.Offset >> 16)
	b[6] = byte(r.Offset >> 8)
	b[7] = byte(r.Offset)
	hasher.Write(b[:])

	b[0] = byte(r.Timestamp >> 56)
	b[1] = byte(r.Timestamp >> 48)
	b[2] = byte(r.Timestamp >> 40)
	b[3] = byte(r.Timestamp >> 32)
	b[4] = byte(r.Timestamp >> 24)
	b[5] = byte(r.Timestamp >> 16)
	b[6] = byte(r.Timestamp >> 8)
	b[7] = byte(r.Timestamp)
	hasher.Write(b[:])

	hasher.Write(r.Key)
	hasher.Write(r.Value)
	return hasher.Sum32()
}

import (
	"encoding/binary"
)

func (r *Record) Encode() []byte {
	r.CRC = r.ComputeCRC()
	kLen := len(r.Key)
	vLen := len(r.Value)
	totalLen := 1 + 8 + 8 + 4 + 4 + kLen + 4 + vLen // magic + offset + timestamp + crc + klen + key + vlen + val

	buf := make([]byte, totalLen)
	buf[0] = MagicByte
	binary.BigEndian.PutUint64(buf[1:9], r.Offset)
	binary.BigEndian.PutUint64(buf[9:17], uint64(r.Timestamp))
	binary.BigEndian.PutUint32(buf[17:21], r.CRC)

	binary.BigEndian.PutUint32(buf[21:25], uint32(kLen))
	copy(buf[25:25+kLen], r.Key)

	offset := 25 + kLen
	binary.BigEndian.PutUint32(buf[offset:offset+4], uint32(vLen))
	copy(buf[offset+4:], r.Value)

	return buf
}

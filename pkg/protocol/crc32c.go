package protocol

import (
	"errors"
	"hash/crc32"
)

var ErrInsufficientBytes = errors.New("insufficient bytes for decoding")

var crc32cTable = crc32.MakeTable(crc32.Castagnoli)

func ChecksumCastagnoli(data []byte) uint32 {
	return crc32.Checksum(data, crc32cTable)
}

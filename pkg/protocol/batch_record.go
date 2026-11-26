package protocol

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
)

type RecordBatch struct {
	BaseOffset  uint64
	BatchLength uint32
	CRC32       uint32
	Count       uint32
	Records     []Record
}

func EncodeBatch(batch *RecordBatch) []byte {
	var buf bytes.Buffer
	binary.Write(&buf, binary.BigEndian, batch.BaseOffset)
	binary.Write(&buf, binary.BigEndian, batch.BatchLength)
	binary.Write(&buf, binary.BigEndian, batch.Count)

	for _, r := range batch.Records {
		raw := EncodeRecord(r)
		buf.Write(raw)
	}

	data := buf.Bytes()
	crc := crc32.ChecksumIEEE(data)
	batch.CRC32 = crc
	return data
}

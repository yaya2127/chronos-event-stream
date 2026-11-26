package protocol

import (
	"testing"
)

func TestEncodeBatch(t *testing.T) {
	batch := &RecordBatch{
		BaseOffset: 100,
		Count:      2,
		Records: []Record{
			{Offset: 100, Key: []byte("k1"), Value: []byte("v1")},
			{Offset: 101, Key: []byte("k2"), Value: []byte("v2")},
		},
	}

	data := EncodeBatch(batch)
	if len(data) == 0 {
		t.Fatal("encoded batch cannot be empty")
	}
	if batch.CRC32 == 0 {
		t.Fatal("expected non-zero CRC32 checksum")
	}
}

package protocol

import (
	"testing"
)

func BenchmarkEncodeBatch_10Records(b *testing.B) {
	batch := &RecordBatch{
		BaseOffset: 1000,
		Count:      10,
		Records:    make([]Record, 10),
	}
	for i := range batch.Records {
		batch.Records[i] = Record{Offset: uint64(i), Key: []byte("k"), Value: []byte("v")}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = EncodeBatch(batch)
	}
}

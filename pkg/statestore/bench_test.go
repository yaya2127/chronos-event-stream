package statestore

import (
	"testing"
)

func BenchmarkKTableStore_Put(b *testing.B) {
	store := NewKTableStore()
	key := []byte("aggregate:tx_count")
	val := []byte("1250000")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = store.Put(key, val)
	}
}

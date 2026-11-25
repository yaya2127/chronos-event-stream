package storage

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestRingBufferReadWrite(t *testing.T) {
	rb := NewRingBuffer(4)

	for i := uint64(0); i < 4; i++ {
		rec := protocol.NewRecord([]byte("k"), []byte("v"))
		rec.Offset = i
		rb.Push(rec)
	}

	rec, found := rb.Get(2)
	if !found || rec.Offset != 2 {
		t.Errorf("expected offset 2 in ring buffer")
	}

	// Push 5th item, overwriting offset 0
	rec5 := protocol.NewRecord([]byte("k5"), []byte("v5"))
	rec5.Offset = 4
	rb.Push(rec5)

	_, found0 := rb.Get(0)
	if found0 {
		t.Errorf("expected offset 0 evicted from ring buffer")
	}

	recNew, foundNew := rb.Get(4)
	if !foundNew || recNew.Offset != 4 {
		t.Errorf("expected offset 4 found in ring buffer")
	}
}

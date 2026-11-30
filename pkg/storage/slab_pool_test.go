package storage

import "testing"

func TestSlabPool_Recycle(t *testing.T) {
	pool := NewSlabPool()
	buf := pool.Acquire()
	if len(*buf) != DefaultSlabSize {
		t.Fatalf("expected size %d, got %d", DefaultSlabSize, len(*buf))
	}
	pool.Release(buf)
}

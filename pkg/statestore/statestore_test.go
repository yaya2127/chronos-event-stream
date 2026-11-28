package statestore

import (
	"bytes"
	"testing"
)

func TestKTableStore_PutGet(t *testing.T) {
	store := NewKTableStore()
	key := []byte("user:1001:balance")
	val := []byte("45000.75")

	if err := store.Put(key, val); err != nil {
		t.Fatalf("failed to put: %v", err)
	}

	got, err := store.Get(key)
	if err != nil || !bytes.Equal(got, val) {
		t.Fatalf("expected value %s, got %s (err: %v)", string(val), string(got), err)
	}

	missing, err := store.Get([]byte("user:9999"))
	if err == nil || missing != nil {
		t.Fatal("expected error for non-existent key")
	}
}

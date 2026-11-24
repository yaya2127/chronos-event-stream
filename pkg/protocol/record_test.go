package protocol

import (
	"bytes"
	"testing"
)

func TestRecordEncodeDecode(t *testing.T) {
	rec := NewRecord([]byte("order_id_102"), []byte(`{"price": 49.99, "currency": "USD"}`))
	rec.Offset = 42

	encoded := rec.Encode()
	decoded, n, err := DecodeRecord(encoded)
	if err != nil {
		t.Fatalf("DecodeRecord failed: %v", err)
	}

	if n != len(encoded) {
		t.Errorf("expected %d bytes consumed, got %d", len(encoded), n)
	}
	if decoded.Offset != 42 {
		t.Errorf("expected offset 42, got %d", decoded.Offset)
	}
	if !bytes.Equal(decoded.Key, rec.Key) {
		t.Errorf("key mismatch: %s vs %s", decoded.Key, rec.Key)
	}
	if !bytes.Equal(decoded.Value, rec.Value) {
		t.Errorf("value mismatch: %s vs %s", decoded.Value, rec.Value)
	}
}

func TestCorruptRecordCRC(t *testing.T) {
	rec := NewRecord([]byte("key"), []byte("value"))
	encoded := rec.Encode()

	// Corrupt a byte in the value
	encoded[len(encoded)-1] ^= 0xFF

	_, _, err := DecodeRecord(encoded)
	if err != ErrCorruptRecord {
		t.Fatalf("expected ErrCorruptRecord, got %v", err)
	}
}

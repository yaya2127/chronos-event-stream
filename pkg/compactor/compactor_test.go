package compactor

import "testing"

func TestLogCompactor(t *testing.T) {
	c := NewLogCompactor()
	c.Put("user:101", []byte("active"))
	c.Put("user:101", nil) // tombstone
	if _, ok := c.retainedLogs["user:101"]; ok {
		t.Fatal("expected key to be removed upon tombstone")
	}
}

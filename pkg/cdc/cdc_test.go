package cdc

import "testing"

func TestTransformToDebezium(t *testing.T) {
	ev := WalEvent{
		LSN:       1024,
		Table:     "accounts",
		Operation: "INSERT",
		Payload:   map[string]interface{}{"id": 1, "balance": 500.0},
	}
	deb := TransformToDebezium(ev)
	if deb.Op != "c" || deb.After["id"] != 1 {
		t.Fatal("unexpected transformation output")
	}
}

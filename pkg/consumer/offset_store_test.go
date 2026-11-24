package consumer

import (
	"testing"
)

func TestOffsetStoreCommitAndFetch(t *testing.T) {
	store := NewOffsetStore()
	store.CommitOffset("audit-group", "tx-logs", 0, 1024, "batch-5")

	offset, found := store.GetOffset("audit-group", "tx-logs", 0)
	if !found {
		t.Fatal("expected offset found")
	}
	if offset != 1024 {
		t.Errorf("expected offset 1024, got %d", offset)
	}

	_, found2 := store.GetOffset("audit-group", "tx-logs", 1)
	if found2 {
		t.Error("expected partition 1 not found")
	}
}

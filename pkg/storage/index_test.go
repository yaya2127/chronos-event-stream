package storage

import (
	"path/filepath"
	"testing"
)

func TestIndexSearch(t *testing.T) {
	tmpDir := t.TempDir()
	indexPath := filepath.Join(tmpDir, "000.index")
	idx, err := NewIndex(indexPath)
	if err != nil {
		t.Fatalf("failed to open index: %v", err)
	}
	defer idx.Close()

	idx.Write(0, 0)
	idx.Write(10, 500)
	idx.Write(20, 1200)

	pos, err := idx.Lookup(10)
	if err != nil {
		t.Fatalf("lookup 10 failed: %v", err)
	}
	if pos != 500 {
		t.Errorf("expected pos 500, got %d", pos)
	}

	posFloor, err := idx.Lookup(15)
	if err != nil {
		t.Fatalf("lookup 15 failed: %v", err)
	}
	if posFloor != 500 {
		t.Errorf("expected floor pos 500 for offset 15, got %d", posFloor)
	}
}

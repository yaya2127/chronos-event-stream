package storage

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestCompactorScanLatestOffsets(t *testing.T) {
	tmpDir := t.TempDir()
	p, _ := NewPartition(tmpDir, "users", 0, 1024*1024)
	defer p.Close()

	p.Append(protocol.NewRecord([]byte("user_1"), []byte("name: Alice")))
	p.Append(protocol.NewRecord([]byte("user_2"), []byte("name: Bob")))
	p.Append(protocol.NewRecord([]byte("user_1"), []byte("name: Alice Smith"))) // latest user_1

	compactor := NewCompactor(p)
	latest, err := compactor.ScanLatestOffsets()
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}

	if latest["user_1"] != 2 {
		t.Errorf("expected user_1 latest offset 2, got %d", latest["user_1"])
	}
	if latest["user_2"] != 1 {
		t.Errorf("expected user_2 latest offset 1, got %d", latest["user_2"])
	}
}

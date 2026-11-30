package tiered

import (
	"context"
	"testing"
)

func TestS3Archiver(t *testing.T) {
	a := NewS3Archiver("chronos-cold-tier", "minio.internal:9000")
	err := a.ArchiveSegment(context.Background(), "seg-1001", []byte("sample"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

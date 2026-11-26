package storage

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"
)

func TestLocalTieredBackend(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "chronos-tiered-*")
	defer os.RemoveAll(tmpDir)

	backend := NewLocalTieredBackend(tmpDir)
	ctx := context.Background()
	payload := []byte("cold segment archived data payload")

	err := backend.UploadSegment(ctx, "orders", 0, 1000, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("failed to upload: %v", err)
	}

	rc, err := backend.DownloadSegment(ctx, "orders", 0, 1000)
	if err != nil {
		t.Fatalf("failed to download: %v", err)
	}
	defer rc.Close()

	data, _ := io.ReadAll(rc)
	if !bytes.Equal(data, payload) {
		t.Fatalf("downloaded data mismatch")
	}
}

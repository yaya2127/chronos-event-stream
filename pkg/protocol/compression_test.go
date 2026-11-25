package protocol

import (
	"bytes"
	"testing"
)

func TestGzipCompressionRoundtrip(t *testing.T) {
	original := bytes.Repeat([]byte("chronos_event_stream_high_throughput_log_entry_"), 20)
	compressed, err := CompressPayload(CodecGzip, original)
	if err != nil {
		t.Fatalf("compression failed: %v", err)
	}

	if len(compressed) >= len(original) {
		t.Errorf("expected compression ratio < 1.0, got %d bytes vs original %d", len(compressed), len(original))
	}

	decompressed, err := DecompressPayload(CodecGzip, compressed)
	if err != nil {
		t.Fatalf("decompression failed: %v", err)
	}

	if !bytes.Equal(decompressed, original) {
		t.Errorf("decompressed data mismatch")
	}
}

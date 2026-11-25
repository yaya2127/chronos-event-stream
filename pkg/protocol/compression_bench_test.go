package protocol

import (
	"bytes"
	"testing"
)

func BenchmarkGzipCompression(b *testing.B) {
	data := bytes.Repeat([]byte("json_telemetry_metric_key_value_sample_record_"), 10)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = CompressPayload(CodecGzip, data)
	}
}

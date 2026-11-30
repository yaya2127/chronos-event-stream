package protocol

import "testing"

func BenchmarkCRC32C(b *testing.B) {
	data := make([]byte, 4096)
	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = ChecksumCastagnoli(data)
	}
}

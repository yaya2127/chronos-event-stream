package security

import (
	"testing"
)

func BenchmarkPayloadCipher_Encrypt4KB(b *testing.B) {
	key, _ := GenerateRandomKey()
	cipher, _ := NewPayloadCipher(key)
	data := make([]byte, 4096)

	b.SetBytes(4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = cipher.Encrypt(data)
	}
}

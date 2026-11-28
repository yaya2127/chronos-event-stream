package protocol

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func BenchmarkDecodeKafkaRequestHeader(b *testing.B) {
	var buf bytes.Buffer
	binary.Write(&buf, binary.BigEndian, ApiKeyProduce)
	binary.Write(&buf, binary.BigEndian, uint16(1))
	binary.Write(&buf, binary.BigEndian, uint32(99))
	clientId := "bench"
	binary.Write(&buf, binary.BigEndian, int16(len(clientId)))
	buf.WriteString(clientId)
	raw := buf.Bytes()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = DecodeKafkaRequestHeader(bytes.NewReader(raw))
	}
}

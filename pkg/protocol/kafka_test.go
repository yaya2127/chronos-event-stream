package protocol

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestKafkaHeaderDecode(t *testing.T) {
	var buf bytes.Buffer
	binary.Write(&buf, binary.BigEndian, ApiKeyProduce)
	binary.Write(&buf, binary.BigEndian, uint16(1))
	binary.Write(&buf, binary.BigEndian, uint32(42))
	clientId := "chronos-client"
	binary.Write(&buf, binary.BigEndian, int16(len(clientId)))
	buf.WriteString(clientId)

	header, err := DecodeKafkaRequestHeader(&buf)
	if err != nil {
		t.Fatalf("failed to decode header: %v", err)
	}

	if header.ApiKey != ApiKeyProduce || header.CorrelationId != 42 || header.ClientId != clientId {
		t.Fatalf("header decoded mismatch: %+v", header)
	}
}

func TestKafkaFetchResponse(t *testing.T) {
	resp := &KafkaFetchResponse{
		CorrelationId: 101,
		ErrorCode:     0,
		HighWatermark: 5000,
		RecordData:    []byte("record-payload"),
	}
	encoded := EncodeKafkaFetchResponse(resp)
	if len(encoded) == 0 {
		t.Fatal("encoded fetch response cannot be empty")
	}
}

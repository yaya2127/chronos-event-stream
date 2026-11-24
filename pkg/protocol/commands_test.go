package protocol

import (
	"encoding/json"
	"testing"
)

func TestCommandEncodeDecode(t *testing.T) {
	req := ProduceRequest{
		Topic:     "payments",
		Partition: 0,
		Key:       []byte("tx_1"),
		Value:     []byte("amt_500"),
	}

	buf, err := EncodeCommand(CmdProduce, req)
	if err != nil {
		t.Fatalf("EncodeCommand failed: %v", err)
	}

	cmdType, payload := DecodeCommandHeader(buf)
	if cmdType != CmdProduce {
		t.Fatalf("expected CmdProduce (1), got %d", cmdType)
	}

	var decoded ProduceRequest
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal payload failed: %v", err)
	}

	if decoded.Topic != "payments" {
		t.Errorf("expected topic payments, got %s", decoded.Topic)
	}
}

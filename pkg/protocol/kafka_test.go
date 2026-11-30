package protocol

import "testing"

func TestKafkaFetchResponse_Encode(t *testing.T) {
	resp := &KafkaFetchResponse{ThrottleTimeMs: 0, ErrorCode: 0, SessionID: 42}
	bytes := resp.Encode()
	if len(bytes) != 10 {
		t.Fatalf("expected 10 bytes, got %d", len(bytes))
	}
}

package protocol

import (
	"encoding/json"
	"testing"
)

func TestGroupProtocolSerialization(t *testing.T) {
	req := JoinGroupRequest{
		GroupID:   "fraud-detection",
		MemberID:  "node-01",
		Protocols: []string{"roundrobin", "range"},
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded JoinGroupRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if decoded.GroupID != "fraud-detection" {
		t.Errorf("expected group fraud-detection, got %s", decoded.GroupID)
	}
}

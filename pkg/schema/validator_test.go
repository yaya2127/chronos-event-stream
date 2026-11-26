package schema

import (
	"testing"
)

func TestSchemaRegistry(t *testing.T) {
	reg := NewRegistry()
	val := NewValidator(reg)

	def, err := val.Register("telemetry-events", TypeJSON, `{"type":"object","properties":{"id":{"type":"string"}}}`)
	if err != nil {
		t.Fatalf("failed to register schema: %v", err)
	}

	if def.Version != 1 || def.ID != 1 {
		t.Errorf("expected version 1, ID 1, got ver=%d, id=%d", def.Version, def.ID)
	}

	def2, _ := val.Register("telemetry-events", TypeJSON, `{"type":"object","properties":{"id":{"type":"string"},"ts":{"type":"integer"}}}`)
	if def2.Version != 2 {
		t.Errorf("expected version 2, got %d", def2.Version)
	}
}

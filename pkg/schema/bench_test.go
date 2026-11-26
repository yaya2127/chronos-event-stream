package schema

import (
	"testing"
)

func BenchmarkSchemaRegistry_Register(b *testing.B) {
	reg := NewRegistry()
	val := NewValidator(reg)
	defStr := `{"type":"object"}`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = val.Register("bench-subject", TypeJSON, defStr)
	}
}

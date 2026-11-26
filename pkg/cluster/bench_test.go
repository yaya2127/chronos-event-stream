package cluster

import (
	"testing"
)

func BenchmarkISRTracker_UpdateHighWatermark(b *testing.B) {
	tracker := NewISRTracker("leader", 50)
	tracker.inSyncNodes["f1"] = true
	tracker.inSyncNodes["f2"] = true
	offsets := map[string]uint64{"leader": 1000, "f1": 990, "f2": 995}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tracker.UpdateHighWatermark(offsets)
	}
}

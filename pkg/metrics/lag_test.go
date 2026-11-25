package metrics

import (
	"testing"
)

func TestMetricsLagTracking(t *testing.T) {
	mc := NewMetricsCollector()
	mc.SetConsumerLag("orders", 0, 42)
	mc.RecordCompressionSavings(1024)

	if mc.TotalBytesOut.Load() < 1024 {
		t.Errorf("expected bytes saved recorded")
	}
}

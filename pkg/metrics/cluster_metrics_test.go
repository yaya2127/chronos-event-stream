package metrics

import (
	"strings"
	"testing"
)

func TestClusterMetrics_Export(t *testing.T) {
	cm := NewClusterMetrics()
	cm.underReplicatedCount = 0
	cm.isrsTotal = 3

	out := cm.ExportOpenMetrics()
	if !strings.Contains(out, "chronos_cluster_isr_total 3") {
		t.Errorf("expected isr_total 3 in metric output")
	}
}

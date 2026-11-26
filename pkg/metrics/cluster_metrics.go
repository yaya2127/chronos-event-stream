package metrics

import (
	"fmt"
	"strings"
	"sync"
)

type ClusterMetrics struct {
	mu                   sync.RWMutex
	underReplicatedCount int
	isrsTotal            int
	replicationLagMs     map[string]int64
}

func NewClusterMetrics() *ClusterMetrics {
	return &ClusterMetrics{
		replicationLagMs: make(map[string]int64),
	}
}

func (c *ClusterMetrics) ExportOpenMetrics() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var sb strings.Builder
	sb.WriteString("# HELP chronos_cluster_under_replicated_partitions Under-replicated count\n")
	sb.WriteString(fmt.Sprintf("chronos_cluster_under_replicated_partitions %d\n", c.underReplicatedCount))
	sb.WriteString("# HELP chronos_cluster_isr_total Active In-Sync Replicas\n")
	sb.WriteString(fmt.Sprintf("chronos_cluster_isr_total %d\n", c.isrsTotal))
	return sb.String()
}

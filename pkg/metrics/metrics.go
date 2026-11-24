package metrics

import (
	"sync/atomic"
)

type MetricsCollector struct {
	TotalPublished atomic.Uint64
	TotalConsumed  atomic.Uint64
	TotalBytesIn   atomic.Uint64
	TotalBytesOut  atomic.Uint64
	ActiveTopics   atomic.Int64
}

func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{}
}

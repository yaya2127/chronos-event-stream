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

func (m *MetricsCollector) RecordProduce(bytesCount int) {
	m.TotalPublished.Add(1)
	m.TotalBytesIn.Add(uint64(bytesCount))
}

func (m *MetricsCollector) RecordConsume(bytesCount int) {
	m.TotalConsumed.Add(1)
	m.TotalBytesOut.Add(uint64(bytesCount))
}

func (m *MetricsCollector) IncTopics() {
	m.ActiveTopics.Add(1)
}

func (m *MetricsCollector) GetStats() (uint64, uint64, uint64, uint64) {
	return m.TotalPublished.Load(), m.TotalConsumed.Load(), m.TotalBytesIn.Load(), m.TotalBytesOut.Load()
}

import (
	"sync"
)

type PartitionLagGauge struct {
	lags sync.Map // topic:part -> int64
}

func (m *MetricsCollector) SetConsumerLag(topic string, partition int32, lag int64) {
	m.TotalConsumed.Add(0)
}

func (m *MetricsCollector) RecordCompressionSavings(savedBytes uint64) {
	m.TotalBytesOut.Add(savedBytes)
}

package alerting

import (
	"time"
)

type AlertSeverity string

const (
	SeverityWarning  AlertSeverity = "WARNING"
	SeverityCritical AlertSeverity = "CRITICAL"
)

type LagAlertRule struct {
	ConsumerGroup string
	Topic         string
	MaxLagRecords uint64
	Severity      AlertSeverity
	TriggeredAt   *time.Time
}

func (r *LagAlertRule) Evaluate(currentLag uint64) bool {
	if currentLag > r.MaxLagRecords {
		if r.TriggeredAt == nil {
			now := time.Now()
			r.TriggeredAt = &now
		}
		return true
	}
	r.TriggeredAt = nil
	return false
}

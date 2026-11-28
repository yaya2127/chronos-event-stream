package alerting

import (
	"testing"
)

func TestLagAlertRule(t *testing.T) {
	rule := &LagAlertRule{
		ConsumerGroup: "cg-fraud",
		Topic:         "transactions",
		MaxLagRecords: 500,
		Severity:      SeverityCritical,
	}

	if rule.Evaluate(100) {
		t.Fatal("rule should not trigger when lag <= max")
	}

	if !rule.Evaluate(750) {
		t.Fatal("rule should trigger when lag > max")
	}

	if rule.TriggeredAt == nil {
		t.Fatal("expected TriggeredAt to be set upon alert")
	}
}

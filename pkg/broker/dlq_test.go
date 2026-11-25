package broker

import (
	"testing"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestDLQDiversion(t *testing.T) {
	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: t.TempDir(), MaxSegmentBytes: 1024 * 1024},
	}
	b := NewBroker(cfg)
	b.CreateTopic("invoices", 1)

	dlq := NewDLQManager(b, DefaultDLQPolicy())
	rec := protocol.NewRecord([]byte("inv_99"), []byte("corrupted_json_payload"))

	key := string(rec.Key)
	dlq.RecordFailure(key)
	dlq.RecordFailure(key)
	dlq.RecordFailure(key)

	if !dlq.ShouldDivert(key) {
		t.Fatal("expected record to meet diversion threshold")
	}

	partID, off, err := dlq.RoutePoisonPill("invoices", rec, "parse_error")
	if err != nil {
		t.Fatalf("RoutePoisonPill failed: %v", err)
	}

	dlqTopic, err := b.GetTopic("dlq.invoices")
	if err != nil {
		t.Fatalf("expected dlq.invoices topic created: %v", err)
	}

	recs, _, err := b.Fetch("dlq.invoices", partID, off, 1)
	if err != nil || len(recs) == 0 {
		t.Fatalf("failed to fetch from DLQ: %v", err)
	}

	if recs[0].Headers["X-DLQ-Reason"] != "parse_error" {
		t.Errorf("DLQ reason header mismatch: %s", recs[0].Headers["X-DLQ-Reason"])
	}
}

package metrics

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricsExporter(t *testing.T) {
	mc := NewMetricsCollector()
	mc.RecordProduce(512)
	mc.RecordConsume(256)

	handler := ExporterHandler(mc)
	req := httptest.NewRequest("GET", "/metrics", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	body := rec.Body.String()

	if !strings.Contains(body, "chronos_messages_published_total 1") {
		t.Errorf("expected 1 published message in metrics, got:\n%s", body)
	}
	if !strings.Contains(body, "chronos_bytes_in_total 512") {
		t.Errorf("expected 512 bytes in, got:\n%s", body)
	}
}

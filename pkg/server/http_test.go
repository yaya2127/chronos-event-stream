package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/broker"
)

func TestHTTPProduceEndpoint(t *testing.T) {
	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: t.TempDir(), MaxSegmentBytes: 1024 * 1024},
	}
	b := broker.NewBroker(cfg)
	b.CreateTopic("http-orders", 1)

	server := NewHTTPServer(8080, b)
	body := []byte(`{"topic":"http-orders","key":"user_44","value":"order_created"}`)
	req := httptest.NewRequest("POST", "/api/v1/produce", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}
}

package server

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/broker"
)

func TestWebSocketStreamerEndpoint(t *testing.T) {
	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: t.TempDir(), MaxSegmentBytes: 1024 * 1024},
	}
	b := broker.NewBroker(cfg)
	b.CreateTopic("live-events", 1)
	b.Produce("live-events", []byte("k1"), []byte("v1"))

	streamer := NewWebSocketStreamer(b)
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	req := httptest.NewRequest("GET", "/ws/stream?topic=live-events", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	streamer.ServeHTTP(rec, req)
	if rec.Header().Get("Content-Type") != "text/event-stream" {
		t.Errorf("expected text/event-stream content type, got %s", rec.Header().Get("Content-Type"))
	}
}

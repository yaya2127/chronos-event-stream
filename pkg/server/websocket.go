package server

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/yaya2127/chronos-event-stream/pkg/broker"
)

type WebSocketStreamer struct {
	broker *broker.Broker
	clients sync.Map
}

func NewWebSocketStreamer(b *broker.Broker) *WebSocketStreamer {
	return &WebSocketStreamer{broker: b}
}

func (ws *WebSocketStreamer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	topic := r.URL.Query().Get("topic")
	if topic == "" {
		http.Error(w, "topic required", http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	var curOffset uint64 = 0
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			recs, hwm, err := ws.broker.Fetch(topic, 0, curOffset, 10)
			if err == nil && len(recs) > 0 {
				for _, rec := range recs {
					fmt.Fprintf(w, "data: {"offset":%d,"key":"%s","value":"%s"}\n\n",
						rec.Offset, string(rec.Key), string(rec.Value))
					curOffset = rec.Offset + 1
				}
				flusher.Flush()
			}
			_ = hwm
		}
	}
}

func (ws *WebSocketStreamer) ActiveClientsCount() int {
	count := 0
	ws.clients.Range(func(_, _ any) bool {
		count++
		return true
	})
	return count
}

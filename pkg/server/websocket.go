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

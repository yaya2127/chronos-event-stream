package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/yaya2127/chronos-event-stream/pkg/broker"
)

type HTTPServer struct {
	port   int
	broker *broker.Broker
	mux    *http.ServeMux
}

func NewHTTPServer(port int, b *broker.Broker) *HTTPServer {
	s := &HTTPServer{
		port:   port,
		broker: b,
		mux:    http.NewServeMux(),
	}
	s.routes()
	return s
}

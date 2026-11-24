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

type CreateTopicReq struct {
	Name       string `json:"name"`
	Partitions int32  `json:"partitions"`
}

func (s *HTTPServer) routes() {
	s.mux.HandleFunc("/api/v1/topics", s.handleTopics)
	s.mux.HandleFunc("/api/v1/produce", s.handleProduce)
	s.mux.HandleFunc("/api/v1/fetch", s.handleFetch)
	s.mux.HandleFunc("/api/v1/stream", s.handleSSEStream)
}

func (s *HTTPServer) handleTopics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateTopicReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	topic, err := s.broker.CreateTopic(req.Name, req.Partitions)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, `{"topic":"%s","status":"created"}`, topic.Name)
}

type ProducePayload struct {
	Topic string `json:"topic"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

func (s *HTTPServer) handleProduce(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload ProducePayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	partID, off, err := s.broker.Produce(payload.Topic, []byte(payload.Key), []byte(payload.Value))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"partition":%d,"offset":%d}`, partID, off)
}

func (s *HTTPServer) handleFetch(w http.ResponseWriter, r *http.Request) {
	topic := r.URL.Query().Get("topic")
	partStr := r.URL.Query().Get("partition")
	offStr := r.URL.Query().Get("offset")

	partID, _ := strconv.Atoi(partStr)
	offset, _ := strconv.ParseUint(offStr, 10, 64)

	records, hwm, err := s.broker.Fetch(topic, int32(partID), offset, 50)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"records":   records,
		"highwater": hwm,
	})
}

func (s *HTTPServer) handleSSEStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	topic := r.URL.Query().Get("topic")
	fmt.Fprintf(w, "data: Connected to stream for %s\n\n", topic)
	flusher.Flush()
}

func (s *HTTPServer) Handler() http.Handler {
	return s.mux
}

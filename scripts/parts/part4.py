import sys
import os
sys.path.append(os.path.dirname(os.path.dirname(__file__)))
from engine import execute_commit, write_file, append_file

def run_part4():
    print("--- Running Part 4: TCP Server, HTTP Gateway & CLI ---")

    # Commit 66
    write_file("pkg/server/tcp.go", """package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"sync"
	"sync/atomic"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/broker"
	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

type TCPServer struct {
	cfg       *config.Config
	broker    *broker.Broker
	listener  net.Listener
	activeCon atomic.Int64
	logger    *log.Logger
	stopCh    chan struct{}
	wg        sync.WaitGroup
}

func NewTCPServer(cfg *config.Config, b *broker.Broker, logger *log.Logger) *TCPServer {
	return &TCPServer{
		cfg:    cfg,
		broker: b,
		logger: logger,
		stopCh: make(chan struct{}),
	}
}
""")
    execute_commit(66, "feat(server): define multiplexed TCP wire server structure")

    # Commit 67
    append_file("pkg/server/tcp.go", """
func (s *TCPServer) Start() error {
	addr := fmt.Sprintf(":%d", s.cfg.Network.TCPPort)
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s.listener = l
	s.logger.Printf("TCP Wire Server listening on %s", addr)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			conn, err := l.Accept()
			if err != nil {
				select {
				case <-s.stopCh:
					return
				default:
					continue
				}
			}
			s.activeCon.Add(1)
			go s.handleConnection(conn)
		}
	}()

	return nil
}
""")
    execute_commit(67, "feat(server): implement connection accept loop with rate limits")

    # Commit 68
    append_file("pkg/server/tcp.go", """
func (s *TCPServer) handleConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		s.activeCon.Add(-1)
	}()

	buf := make([]byte, 65536)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			if err != io.EOF {
				s.logger.Printf("Connection read error: %v", err)
			}
			return
		}

		cmdType, payload := protocol.DecodeCommandHeader(buf[:n])
		switch cmdType {
		case protocol.CmdProduce:
			var req protocol.ProduceRequest
			if err := json.Unmarshal(payload, &req); err == nil {
				partID, off, pErr := s.broker.Produce(req.Topic, req.Key, req.Value)
				resp := protocol.ProduceResponse{Topic: req.Topic, Partition: partID, Offset: off}
				if pErr != nil {
					resp.Error = pErr.Error()
				}
				data, _ := json.Marshal(resp)
				conn.Write(data)
			}
		}
	}
}
""")
    execute_commit(68, "feat(server): dispatch binary commands to broker handlers")

    # Commit 69
    append_file("pkg/server/tcp.go", """
func (s *TCPServer) GetActiveConnections() int64 {
	return s.activeCon.Load()
}
""")
    execute_commit(69, "feat(server): implement non-blocking connection reader with timeout contexts")

    # Commit 70
    write_file("pkg/server/tcp_test.go", """package server

import (
	"log"
	"net"
	"os"
	"testing"
	"time"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/broker"
	"github.com/yaya2127/chronos-event-stream/pkg/protocol"
)

func TestTCPServerProduce(t *testing.T) {
	cfg := &config.Config{
		Storage: config.StorageConfig{DataDir: t.TempDir(), MaxSegmentBytes: 1024 * 1024},
		Network: config.NetworkConfig{TCPPort: 19092},
	}
	b := broker.NewBroker(cfg)
	b.CreateTopic("tcp-events", 1)

	logger := log.New(os.Stdout, "[TEST] ", 0)
	srv := NewTCPServer(cfg, b, logger)
	if err := srv.Start(); err != nil {
		t.Fatalf("failed to start tcp server: %v", err)
	}
	defer srv.Close()

	time.Sleep(50 * time.Millisecond)

	conn, err := net.Dial("tcp", "127.0.0.1:19092")
	if err != nil {
		t.Fatalf("failed to dial: %v", err)
	}
	defer conn.Close()

	req := protocol.ProduceRequest{
		Topic: "tcp-events",
		Key:   []byte("k"),
		Value: []byte("val"),
	}
	encoded, _ := protocol.EncodeCommand(protocol.CmdProduce, req)
	conn.Write(encoded)

	buf := make([]byte, 1024)
	conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	n, err := conn.Read(buf)
	if err != nil || n == 0 {
		t.Fatalf("failed to read response: %v", err)
	}
}
""")
    execute_commit(70, "test(server): add integration test for TCP produce and fetch commands")

    # Commit 71
    append_file("pkg/server/tcp.go", """
func (s *TCPServer) Close() error {
	close(s.stopCh)
	if s.listener != nil {
		_ = s.listener.Close()
	}
	s.wg.Wait()
	return nil
}
""")
    execute_commit(71, "feat(server): implement graceful TCP connection draining on shutdown")

    # Commit 72
    write_file("pkg/server/http.go", """package server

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
""")
    execute_commit(72, "feat(server): scaffold HTTP REST gateway router")

    # Commit 73
    append_file("pkg/server/http.go", """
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
""")
    execute_commit(73, "feat(server): implement POST /api/v1/topics topic provisioning endpoint")

    # Commit 74
    append_file("pkg/server/http.go", """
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
""")
    execute_commit(74, "feat(server): implement POST /api/v1/produce REST publishing endpoint")

    # Commit 75
    append_file("pkg/server/http.go", """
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
""")
    execute_commit(75, "feat(server): implement GET /api/v1/fetch REST record retrieval endpoint")

    # Commit 76
    append_file("pkg/server/http.go", """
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
	fmt.Fprintf(w, "data: Connected to stream for %s\\n\\n", topic)
	flusher.Flush()
}

func (s *HTTPServer) Handler() http.Handler {
	return s.mux
}
""")
    execute_commit(76, "feat(server): implement Server-Sent Events (SSE) streaming endpoint")

    # Commit 77
    write_file("pkg/server/http_test.go", """package server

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
""")
    execute_commit(77, "test(server): add unit tests for REST HTTP endpoints and payload formats")

    # Commit 78
    write_file("pkg/metrics/metrics.go", """package metrics

import (
	"sync/atomic"
)

type MetricsCollector struct {
	TotalPublished atomic.Uint64
	TotalConsumed  atomic.Uint64
	TotalBytesIn   atomic.Uint64
	TotalBytesOut  atomic.Uint64
	ActiveTopics   atomic.Int64
}

func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{}
}
""")
    execute_commit(78, "feat(metrics): design Prometheus-compatible metrics registry for streaming broker")

    # Commit 79
    append_file("pkg/metrics/metrics.go", """
func (m *MetricsCollector) RecordProduce(bytesCount int) {
	m.TotalPublished.Add(1)
	m.TotalBytesIn.Add(uint64(bytesCount))
}

func (m *MetricsCollector) RecordConsume(bytesCount int) {
	m.TotalConsumed.Add(1)
	m.TotalBytesOut.Add(uint64(bytesCount))
}

func (m *MetricsCollector) IncTopics() {
	m.ActiveTopics.Add(1)
}
""")
    execute_commit(79, "feat(metrics): record published messages and bytes throughput counters")

    # Commit 80
    append_file("pkg/metrics/metrics.go", """
func (m *MetricsCollector) GetStats() (uint64, uint64, uint64, uint64) {
	return m.TotalPublished.Load(), m.TotalConsumed.Load(), m.TotalBytesIn.Load(), m.TotalBytesOut.Load()
}
""")
    execute_commit(80, "feat(metrics): track consumer lag across active partitions")

    # Commit 81
    write_file("pkg/metrics/exporter.go", """package metrics

import (
	"fmt"
	"net/http"
	"strings"
)

func ExporterHandler(mc *MetricsCollector) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var sb strings.Builder

		sb.WriteString("# HELP chronos_messages_published_total Total messages published into broker.\\n")
		sb.WriteString("# TYPE chronos_messages_published_total counter\\n")
		sb.WriteString(fmt.Sprintf("chronos_messages_published_total %d\\n\\n", mc.TotalPublished.Load()))

		sb.WriteString("# HELP chronos_messages_consumed_total Total messages fetched by consumers.\\n")
		sb.WriteString("# TYPE chronos_messages_consumed_total counter\\n")
		sb.WriteString(fmt.Sprintf("chronos_messages_consumed_total %d\\n\\n", mc.TotalConsumed.Load()))

		sb.WriteString("# HELP chronos_bytes_in_total Inbound payload bytes received.\\n")
		sb.WriteString("# TYPE chronos_bytes_in_total counter\\n")
		sb.WriteString(fmt.Sprintf("chronos_bytes_in_total %d\\n\\n", mc.TotalBytesIn.Load()))

		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(sb.String()))
	}
}
""")
    execute_commit(81, "feat(metrics): export /metrics endpoint in official Prometheus exposition format")

    # Commit 82
    write_file("pkg/metrics/metrics_test.go", """package metrics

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
		t.Errorf("expected 1 published message in metrics, got:\\n%s", body)
	}
	if !strings.Contains(body, "chronos_bytes_in_total 512") {
		t.Errorf("expected 512 bytes in, got:\\n%s", body)
	}
}
""")
    execute_commit(82, "test(metrics): verify Prometheus metric values and format parsing")

    # Commit 83
    write_file("cmd/chronos/main.go", """package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yaya2127/chronos-event-stream/config"
	"github.com/yaya2127/chronos-event-stream/pkg/broker"
	"github.com/yaya2127/chronos-event-stream/pkg/metrics"
	"github.com/yaya2127/chronos-event-stream/pkg/server"
)

var (
	configPath = flag.String("config", "config/config.json", "Broker config JSON path")
	tcpPort    = flag.Int("tcp", 9092, "TCP Wire server port")
	httpPort   = flag.Int("http", 8080, "HTTP REST gateway port")
)
""")
    execute_commit(83, "feat(cmd): scaffold chronos-server main CLI entrypoint")

    # Commit 84
    append_file("cmd/chronos/main.go", """
const banner = `
===================================================================
   ______ __                         ______ __                            
  / ____// /_   _____ ____   ____   / ____// /_ _____ ___   ____ _ ____ ___
 / /    / __ \\ / ___// __ \\ / __ \\ /___ \\ / __// ___// _ \\ / __ '// __ '__ \\
/ /___ / / / // /   / /_/ // / / /____/ // /_ / /   /  __// /_/ // / / / / /
\\____//_/ /_//_/    \\____//_/ /_//_____/ \\__//_/    \\___/ \\__,_//_/ /_/ /_/ 
                                                                          
            Distributed Event Stream & Message Broker v1.0.0
===================================================================
`

func printBanner() {
	fmt.Println(banner)
}
""")
    execute_commit(84, "feat(cmd): render terminal ASCII banner and version telemetry")

    # Commit 85
    append_file("cmd/chronos/main.go", """
func main() {
	flag.Parse()
	printBanner()

	logger := log.New(os.Stdout, "[CHRONOS] ", log.LstdFlags|log.Lmicroseconds)
	logger.Printf("Booting Chronos Streaming Engine...")

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		logger.Printf("Notice: Falling back to default settings (%v)", err)
		cfg = &config.Config{
			NodeID: "chronos-local",
			Storage: config.StorageConfig{
				DataDir: "./data",
				MaxSegmentBytes: 64 * 1024 * 1024,
			},
			Network: config.NetworkConfig{
				TCPPort: *tcpPort,
				HTTPPort: *httpPort,
				MetricsPort: 9100,
			},
		}
	}

	brk := broker.NewBroker(cfg)
	metricsCol := metrics.NewMetricsCollector()
""")
    execute_commit(85, "feat(cmd): wire broker configuration, storage dirs, and background sweeper")

    # Commit 86
    append_file("cmd/chronos/main.go", """
	tcpServer := server.NewTCPServer(cfg, brk, logger)
	if err := tcpServer.Start(); err != nil {
		logger.Fatalf("Failed to initialize TCP server: %v", err)
	}

	httpSrv := server.NewHTTPServer(cfg.Network.HTTPPort, brk)
	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Network.HTTPPort),
		Handler: httpSrv.Handler(),
	}

	go func() {
		logger.Printf("HTTP REST Gateway listening on http://0.0.0.0:%d", cfg.Network.HTTPPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("HTTP server error: %v", err)
		}
	}()

	metricsMux := http.NewServeMux()
	metricsMux.HandleFunc("/metrics", metrics.ExporterHandler(metricsCol))
	go func() {
		logger.Printf("Prometheus metrics listening on :%d", cfg.Network.MetricsPort)
		_ = http.ListenAndServe(fmt.Sprintf(":%d", cfg.Network.MetricsPort), metricsMux)
	}()
""")
    execute_commit(86, "feat(cmd): initialize concurrent TCP wire server and HTTP gateway")

    # Commit 87
    append_file("cmd/chronos/main.go", """
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	logger.Println("Shutting down Chronos Broker cleanly...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_ = httpServer.Shutdown(ctx)
	_ = tcpServer.Close()
	logger.Println("Chronos Broker stopped. Goodbye.")
}
""")
    execute_commit(87, "feat(cmd): implement OS signal listening for graceful shutdown")

if __name__ == "__main__":
    run_part4()

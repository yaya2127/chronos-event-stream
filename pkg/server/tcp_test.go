package server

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

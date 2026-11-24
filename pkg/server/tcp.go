package server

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

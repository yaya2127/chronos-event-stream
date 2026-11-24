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

func (s *TCPServer) GetActiveConnections() int64 {
	return s.activeCon.Load()
}

func (s *TCPServer) Close() error {
	close(s.stopCh)
	if s.listener != nil {
		_ = s.listener.Close()
	}
	s.wg.Wait()
	return nil
}

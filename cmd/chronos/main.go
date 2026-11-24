package main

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

const banner = `
===================================================================
   ______ __                         ______ __                            
  / ____// /_   _____ ____   ____   / ____// /_ _____ ___   ____ _ ____ ___
 / /    / __ \ / ___// __ \ / __ \ /___ \ / __// ___// _ \ / __ '// __ '__ \
/ /___ / / / // /   / /_/ // / / /____/ // /_ / /   /  __// /_/ // / / / / /
\____//_/ /_//_/    \____//_/ /_//_____/ \__//_/    \___/ \__,_//_/ /_/ /_/ 
                                                                          
            Distributed Event Stream & Message Broker v1.0.0
===================================================================
`

func printBanner() {
	fmt.Println(banner)
}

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

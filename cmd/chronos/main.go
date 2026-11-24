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

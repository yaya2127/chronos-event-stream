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

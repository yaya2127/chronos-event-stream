package main

import (
	"fmt"
)

func PrintReport(totalMsgs int64, stats LatencyStats) {
	fmt.Println("--------------------------------------------------")
	fmt.Printf("Total Records Processed : %d\n", totalMsgs)
	fmt.Printf("p50 Tail Latency       : %v\n", stats.P50)
	fmt.Printf("p90 Tail Latency       : %v\n", stats.P90)
	fmt.Printf("p99 Tail Latency       : %v\n", stats.P99)
	fmt.Printf("p99.9 Tail Latency     : %v\n", stats.P999)
	fmt.Println("--------------------------------------------------")
}

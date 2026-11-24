package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	fmt.Println("Simulating IoT device telemetry publishing...")
	payload := map[string]any{
		"topic": "device-metrics",
		"key":   "edge-node-7",
		"value": fmt.Sprintf(`{"ts":%d,"voltage":3.3,"status":"OK"}`, time.Now().Unix()),
	}

	data, _ := json.Marshal(payload)
	resp, err := http.Post("http://localhost:8080/api/v1/produce", "application/json", bytes.NewReader(data))
	if err != nil {
		fmt.Printf("Publish error: %v\n", err)
		return
	}
	defer resp.Body.Close()
	fmt.Printf("Published telemetry with status code: %d\n", resp.StatusCode)
}

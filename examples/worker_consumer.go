package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Starting Chronos Event Stream worker consumer...")
	resp, err := http.Get("http://localhost:8080/api/v1/fetch?topic=device-metrics&partition=0&offset=0")
	if err != nil {
		fmt.Printf("Fetch failed: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	fmt.Printf("Fetched batch: %+v\n", result)
}

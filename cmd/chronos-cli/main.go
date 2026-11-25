package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yaya2127/chronos-event-stream/pkg/client"
)

func main() {
	serverURL := flag.String("server", "http://localhost:8080", "Chronos server URL")
	topic := flag.String("topic", "default", "Topic name")
	key := flag.String("key", "", "Message key")
	value := flag.String("value", "", "Message value")
	flag.Parse()

	if *value != "" {
		c := client.NewClient(*serverURL)
		if err := c.Publish(*topic, *key, *value); err != nil {
			fmt.Printf("Publish failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Published message to %s successfully.\n", *topic)
		return
	}

	fmt.Println("Chronos CLI: Pass -topic and -value to publish a message.")
}

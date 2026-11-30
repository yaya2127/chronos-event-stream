package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: chronos-admin <command> [args]")
		os.Exit(1)
	}
	fmt.Printf("Chronos Event Stream Cluster Admin v1.4.0: %s
", os.Args[1])
}

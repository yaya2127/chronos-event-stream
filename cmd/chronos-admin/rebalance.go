package main

import "fmt"

func RebalancePartitions(topic string, targetNodes []string) {
	fmt.Printf("Rebalancing partitions for topic '%s' across %d nodes
", topic, len(targetNodes))
}

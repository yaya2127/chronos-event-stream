package main

import "testing"

func TestRebalance(t *testing.T) {
	RebalancePartitions("financial-ledger", []string{"node-1", "node-2", "node-3"})
}

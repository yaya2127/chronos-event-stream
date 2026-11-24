package consumer

import (
	"testing"
)

func TestRangeAssignor(t *testing.T) {
	assignor := &RangeAssignor{}
	partitions := []int32{0, 1, 2, 3, 4}
	members := []string{"consumer-A", "consumer-B"}

	plan := assignor.Assign(partitions, members)
	if len(plan["consumer-A"]) != 3 || len(plan["consumer-B"]) != 2 {
		t.Errorf("uneven distribution in range assignor: %v", plan)
	}
}

func TestRoundRobinAssignor(t *testing.T) {
	assignor := &RoundRobinAssignor{}
	partitions := []int32{0, 1, 2, 3}
	members := []string{"consumer-A", "consumer-B"}

	plan := assignor.Assign(partitions, members)
	if len(plan["consumer-A"]) != 2 || len(plan["consumer-B"]) != 2 {
		t.Errorf("round robin uneven distribution: %v", plan)
	}
}
